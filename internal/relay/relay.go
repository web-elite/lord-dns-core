package relay

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type udpSession struct {
	conn *net.UDPConn
	last atomic.Int64
}
type tcpRuntime struct { cfg TCPListener; ln net.Listener }
type udpRuntime struct { cfg UDPListener; ln *net.UDPConn; target *net.UDPAddr }

func Run(ctx context.Context, path string) error {
	f, err := Load(path)
	if err != nil { return err }
	var tcps []tcpRuntime
	var udps []udpRuntime
	cleanup := func() {
		for _, x := range tcps { _ = x.ln.Close() }
		for _, x := range udps { _ = x.ln.Close() }
	}
	for i, cfg := range f.TCP {
		ln, err := net.Listen("tcp", cfg.Listen)
		if err != nil { cleanup(); return fmt.Errorf("TCP listener %d (%s): %w", i, cfg.Listen, err) }
		tcps = append(tcps, tcpRuntime{cfg: cfg, ln: ln})
	}
	for i, cfg := range f.UDP {
		local, err := net.ResolveUDPAddr("udp", cfg.Listen)
		if err != nil { cleanup(); return fmt.Errorf("UDP listener %d address: %w", i, err) }
		target, err := net.ResolveUDPAddr("udp", cfg.Upstream)
		if err != nil { cleanup(); return fmt.Errorf("UDP listener %d upstream: %w", i, err) }
		ln, err := net.ListenUDP("udp", local)
		if err != nil { cleanup(); return fmt.Errorf("UDP listener %d (%s): %w", i, cfg.Listen, err) }
		udps = append(udps, udpRuntime{cfg: cfg, ln: ln, target: target})
	}
	var wg sync.WaitGroup
	for _, x := range tcps { x := x; wg.Add(1); go func() { defer wg.Done(); runTCP(ctx, x.cfg, x.ln) }() }
	for _, x := range udps { x := x; wg.Add(1); go func() { defer wg.Done(); runUDP(ctx, x.cfg, x.ln, x.target) }() }
	<-ctx.Done()
	cleanup()
	wg.Wait()
	return nil
}

func runTCP(ctx context.Context, cfg TCPListener, ln net.Listener) {
	defer ln.Close()
	go func() { <-ctx.Done(); _ = ln.Close() }()
	log.Printf("relay TCP %s mode=%s", cfg.Listen, cfg.Mode)
	semaphore := make(chan struct{}, 128)
	for {
		c, err := ln.Accept()
		if err != nil { if ctx.Err() != nil { return }; log.Printf("relay TCP accept: %v", err); continue }
		select {
		case semaphore <- struct{}{}:
			go func(conn net.Conn) { defer func() { <-semaphore }(); handleTCP(conn, cfg) }(c)
		default:
			_ = c.Close()
		}
	}
}

func handleTCP(client net.Conn, cfg TCPListener) {
	defer client.Close()
	target := cfg.Upstream
	var pre []byte
	if cfg.Mode == "tls-sni" {
		name, hello, err := readClientHello(client)
		if err != nil { return }
		pre = hello
		target = selectTarget(cfg.Targets, name)
		if target == "" { return }
	}
	server, err := net.DialTimeout("tcp", target, 8*time.Second)
	if err != nil { return }
	defer server.Close()
	if len(pre) > 0 { if _, err = server.Write(pre); err != nil { return } }
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _, _ = io.Copy(server, client); if c, ok := server.(*net.TCPConn); ok { _ = c.CloseWrite() } }()
	go func() { defer wg.Done(); _, _ = io.Copy(client, server); if c, ok := client.(*net.TCPConn); ok { _ = c.CloseWrite() } }()
	wg.Wait()
}

func selectTarget(targets []Target, name string) string {
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	best, selected := -1, ""
	for _, t := range targets {
		d := strings.TrimSuffix(strings.ToLower(t.Domain), ".")
		match := name == d || (t.IncludeSubdomains && strings.HasSuffix(name, "."+d))
		if match && len(d) > best { best, selected = len(d), t.Upstream }
	}
	return selected
}

func runUDP(ctx context.Context, cfg UDPListener, ln *net.UDPConn, target *net.UDPAddr) {
	defer ln.Close()
	go func() { <-ctx.Done(); _ = ln.Close() }()
	sessions := map[string]*udpSession{}
	defer func() { for _, s := range sessions { _ = s.conn.Close() } }()
	buf := make([]byte, 65535)
	log.Printf("relay UDP %s -> %s", cfg.Listen, cfg.Upstream)
	for {
		_ = ln.SetReadDeadline(time.Now().Add(time.Second))
		n, client, err := ln.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil { return }
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				for key, s := range sessions {
					if time.Since(time.Unix(0, s.last.Load())) > 90*time.Second { _ = s.conn.Close(); delete(sessions, key) }
				}
			}
			continue
		}
		key := client.String()
		s := sessions[key]
		if s == nil {
			if len(sessions) >= 2048 { continue }
			conn, err := net.DialUDP("udp", nil, target)
			if err != nil { continue }
			s = &udpSession{conn: conn}
			sessions[key] = s
			go func(addr *net.UDPAddr, session *udpSession) {
				b := make([]byte, 65535)
				for {
					_ = session.conn.SetReadDeadline(time.Now().Add(90*time.Second))
					count, err := session.conn.Read(b)
					if err != nil { return }
					_, _ = ln.WriteToUDP(b[:count], addr)
					session.last.Store(time.Now().UnixNano())
				}
			}(client, s)
		}
		s.last.Store(time.Now().UnixNano())
		_, _ = s.conn.Write(buf[:n])
	}
}
