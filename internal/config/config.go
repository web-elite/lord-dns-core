package config
import (
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)
type Rule struct {
	Domain string `json:"domain"`
	RecordType string `json:"record_type"`
	Action string `json:"action"`
	Value string `json:"value"`
	Scope string `json:"scope"`
	ClientIP string `json:"client_ip,omitempty"`
	TTL uint32 `json:"ttl"`
	IncludeSubdomains bool `json:"include_subdomains"`
	Enabled bool `json:"enabled"`
}
type Snapshot struct {
	Version int64 `json:"version"`
	GeneratedAt time.Time `json:"generated_at"`
	Rules []Rule `json:"rules"`
}
func (s *Snapshot) Validate() error {
	if s==nil { return errors.New("empty snapshot") }
	if s.Version<0 || len(s.Rules)>10000 { return errors.New("invalid snapshot size or version") }
	for i:=range s.Rules {
		r:=&s.Rules[i]
		r.Domain=NormalizeDomain(r.Domain)
		if !validDomain(r.Domain) { return fmt.Errorf("rule %d: invalid domain",i) }
		r.RecordType=strings.ToUpper(strings.TrimSpace(r.RecordType))
		if r.RecordType!="A" && r.RecordType!="AAAA" { return fmt.Errorf("rule %d: only A and AAAA are supported",i) }
		r.Action=strings.ToLower(strings.TrimSpace(r.Action))
		if r.Action!="override" && r.Action!="block" { return fmt.Errorf("rule %d: invalid action",i) }
		r.Scope=strings.ToLower(strings.TrimSpace(r.Scope))
		if r.Scope!="public" && r.Scope!="registered" { return fmt.Errorf("rule %d: invalid scope",i) }
		if r.Scope=="registered" && net.ParseIP(r.ClientIP)==nil { return fmt.Errorf("rule %d: invalid client IP",i) }
		if r.Action=="override" {
			ip:=net.ParseIP(strings.TrimSpace(r.Value))
			if ip==nil || (r.RecordType=="A" && ip.To4()==nil) || (r.RecordType=="AAAA" && (ip.To4()!=nil || ip.To16()==nil)) { return fmt.Errorf("rule %d: value does not match record type",i) }
			r.Value=ip.String()
		}
		if r.TTL==0 { r.TTL=60 }
		if r.TTL>86400 { return fmt.Errorf("rule %d: TTL too high",i) }
	}
	return nil
}
func NormalizeDomain(v string) string { return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(v)),".") }
func validDomain(v string) bool {
	if v=="" || len(v)>253 || strings.Contains(v,"..") { return false }
	for _,label:=range strings.Split(v,".") {
		if len(label)==0 || len(label)>63 || label[0]=='-' || label[len(label)-1]=='-' { return false }
		for _,c:=range label { if !((c>='a'&&c<='z')||(c>='0'&&c<='9')||c=='-') { return false } }
	}
	return true
}
