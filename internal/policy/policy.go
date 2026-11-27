package policy
import (
	"net"
	"strings"
	"github.com/web-elite/lord-dns-core/internal/config"
)
func Match(s *config.Snapshot,domain,recordType,clientIP string)(config.Rule,bool){
	if s==nil{return config.Rule{},false}
	name:=strings.TrimSuffix(strings.ToLower(domain),".")
	client:=net.ParseIP(clientIP);qtype:=strings.ToUpper(recordType)
	bestScore:=-1;var best config.Rule
	for _,r:=range s.Rules{
		if !r.Enabled || r.RecordType!=qtype{continue}
		host:=config.NormalizeDomain(r.Domain)
		if name!=host && !(r.IncludeSubdomains&&strings.HasSuffix(name,"."+host)){continue}
		score:=len(host)*2
		if r.Scope=="registered"{if client==nil||!client.Equal(net.ParseIP(r.ClientIP)){continue};score++
		}else if r.Scope!="public"{continue}
		if score>bestScore{best=r;bestScore=score}
	}
	return best,bestScore>=0
}
