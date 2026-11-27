package policy
import("testing";"github.com/web-elite/lord-dns-core/internal/config")
func TestRegisteredRuleWins(t *testing.T){
	s:=&config.Snapshot{Rules:[]config.Rule{
		{Domain:"example.com",RecordType:"A",Action:"override",Value:"192.0.2.1",Scope:"public",Enabled:true,IncludeSubdomains:true},
		{Domain:"example.com",RecordType:"A",Action:"override",Value:"198.51.100.2",Scope:"registered",ClientIP:"203.0.113.7",Enabled:true,IncludeSubdomains:true},
	}}
	r,ok:=Match(s,"login.example.com.","A","203.0.113.7");if !ok||r.Value!="198.51.100.2"{t.Fatalf("registered rule not selected: %#v",r)}
	r,ok=Match(s,"login.example.com.","A","203.0.113.8");if !ok||r.Value!="192.0.2.1"{t.Fatalf("public fallback not selected: %#v",r)}
}
