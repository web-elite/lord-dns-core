package dnsserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/rdata"
	"github.com/web-elite/lord-dns-core/internal/config"
	"github.com/web-elite/lord-dns-core/internal/policy"
	"github.com/web-elite/lord-dns-core/internal/ratelimit"
	"github.com/web-elite/lord-dns-core/internal/syncer"
)

type Handler struct {
	snapshot atomic.Pointer[config.Snapshot]
	upstream string
	limiter  *ratelimit.Limiter
}

func Run(ctx context.Context) error {
	listen := env("LORD_DNS_LISTEN", "127.0.0.1:5353")
	upstream := env("LORD_DNS_UPSTREAM", "1.1.1.1:53")
	cache := env("LORD_DNS_CACHE", "/var/lib/lord-dns/config.cache.json")
	interval, err := time.ParseDuration(env("LORD_DNS_POLL_INTERVAL", "60s"))
	if err != nil || interval <= 0 {
		return fmt.Errorf("invalid LORD_DNS_POLL_INTERVAL")
	}
	enableUDP := envBool("LORD_DNS_ENABLE_UDP", true)
	enableTCP := envBool("LORD_DNS_ENABLE_TCP", true)
	if !enableUDP && !enableTCP {
		return errors.New("at least one of DNS UDP or TCP must be enabled")
	}
	if _, _, err := net.SplitHostPort(listen); err != nil {
		return fmt.Errorf("invalid LORD_DNS_LISTEN: %w", err)
	}
	if _, _, err := net.SplitHostPort(upstream); err != nil {
		return fmt.Errorf("invalid LORD_DNS_UPSTREAM: %w", err)
	}

	pub, err := syncer.ParsePublicKey(os.Getenv("LORD_DNS_PUBLIC_KEY"))
	if err != nil {
		return fmt.Errorf("invalid LORD_DNS_PUBLIC_KEY: %w", err)
	}
	h := &Handler{
		upstream: upstream,
		limiter:  ratelimit.New(parseFloat(env("LORD_DNS_RATE_PER_SECOND", "25")), parseFloat(env("LORD_DNS_RATE_BURST", "50")), 4096),
	}
	h.snapshot.Store(&config.Snapshot{})
	updater := &syncer.Updater{
		URL: os.Getenv("LORD_DNS_CONFIG_URL"), Token: os.Getenv("LORD_DNS_NODE_TOKEN"),
		PublicKey: pub, CachePath: cache, Interval: interval,
		OnSnapshot: func(s *config.Snapshot) { h.snapshot.Store(s) },
		CurrentVersion: func() int64 {
			current := h.snapshot.Load()
			if current == nil { return 0 }
			return current.Version
		},
	}
	go updater.Run(ctx)

	var wg sync.WaitGroup
	errCh := make(chan error, 2)
	if enableUDP {
		wg.Add(1)
		go func() { defer wg.Done(); if err := dns.ListenAndServe(listen, "udp", dns.HandlerFunc(h.serve)); err != nil && ctx.Err() == nil { errCh <- fmt.Errorf("DNS UDP %s: %w", listen, err) } }()
	}
	if enableTCP {
		wg.Add(1)
		go func() { defer wg.Done(); if err := dns.ListenAndServe(listen, "tcp", dns.HandlerFunc(h.serve)); err != nil && ctx.Err() == nil { errCh <- fmt.Errorf("DNS TCP %s: %w", listen, err) } }()
	}
	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	}
}

func (h *Handler) serve(ctx context.Context, w dns.ResponseWriter, req *dns.Msg) {
	if len(req.Question) != 1 || req.Opcode != dns.OpcodeQuery {
		h.writeError(w, req, dns.RcodeFormatError)
		return
	}
	client := remoteIP(w.RemoteAddr())
	if !h.limiter.Allow(client) {
		h.writeError(w, req, dns.RcodeRefused)
		return
	}
	q := req.Question[0]
	name := q.Header().Name
	typ := dns.RRToType(q)
	if !req.Security && (typ == dns.TypeA || typ == dns.TypeAAAA) {
		t := "A"
		if typ == dns.TypeAAAA { t = "AAAA" }
		if rule, ok := policy.Match(h.snapshot.Load(), name, t, client); ok {
			resp := response(req)
			switch rule.Action {
			case "block":
				resp.Rcode = dns.RcodeNameError
			case "override":
				ip, parseErr := netip.ParseAddr(rule.Value)
				if parseErr != nil { h.writeError(w, req, dns.RcodeServerFailure); return }
				if t == "A" {
					a := &dns.A{Hdr: dns.Header{Name: name, Class: dns.ClassINET, TTL: rule.TTL}, A: rdata.A{Addr: ip}}
					resp.Answer = append(resp.Answer, a)
				} else {
					a := &dns.AAAA{Hdr: dns.Header{Name: name, Class: dns.ClassINET, TTL: rule.TTL}, AAAA: rdata.AAAA{Addr: ip}}
					resp.Answer = append(resp.Answer, a)
				}
			}
			h.write(w, resp)
			return
		}
	}
	network := "udp"
	if a := w.RemoteAddr(); a != nil && strings.HasPrefix(a.Network(), "tcp") { network = "tcp" }
	upCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	answer, err := dns.Exchange(upCtx, req.Copy(), network, h.upstream)
	if err != nil || answer == nil { h.writeError(w, req, dns.RcodeServerFailure); return }
	answer.ID = req.ID
	answer.Security = req.Security
	answer.UDPSize = req.UDPSize
	h.write(w, answer)
}

func response(req *dns.Msg) *dns.Msg {
	r := &dns.Msg{MsgHeader: req.MsgHeader}
	r.Response = true
	r.Authoritative = false
	r.RecursionAvailable = true
	r.Question = req.Question
	r.Pseudo = req.Pseudo
	r.Security = req.Security
	r.UDPSize = req.UDPSize
	return r
}
func (h *Handler) writeError(w dns.ResponseWriter, req *dns.Msg, code uint16) {
	r := response(req); r.Rcode = code; h.write(w, r)
}
func (h *Handler) write(w dns.ResponseWriter, m *dns.Msg) {
	if e := m.Pack(); e != nil { return }
	if _, e := w.Write(m.Data); e != nil { log.Printf("DNS write: %v", e) }
}
func remoteIP(a net.Addr) string {
	if a == nil { return "" }
	host, _, e := net.SplitHostPort(a.String())
	if e != nil { host = a.String() }
	if ip := net.ParseIP(strings.Trim(host, "[]")); ip != nil { return ip.String() }
	return ""
}
func env(k, d string) string { if v := strings.TrimSpace(os.Getenv(k)); v != "" { return v }; return d }
func parseFloat(v string) float64 { x, e := strconv.ParseFloat(v, 64); if e != nil { return 25 }; return x }

func envBool(k string, fallback bool) bool {
 v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
 if v == "" { return fallback }
 switch v { case "1", "true", "yes", "y", "on": return true; default: return false }
}
