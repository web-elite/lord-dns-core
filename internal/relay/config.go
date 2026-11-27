package relay
import("encoding/json";"fmt";"net";"os";"strings")
type File struct{TCP []TCPListener `json:"tcp"`;UDP []UDPListener `json:"udp"`}
type Target struct{Domain string `json:"domain"`;Upstream string `json:"upstream"`;IncludeSubdomains bool `json:"include_subdomains"`}
type TCPListener struct{Listen string `json:"listen"`;Mode string `json:"mode"`;Upstream string `json:"upstream,omitempty"`;Targets []Target `json:"targets,omitempty"`}
type UDPListener struct{Listen string `json:"listen"`;Upstream string `json:"upstream"`}
func Load(path string)(*File,error){
	b,e:=os.ReadFile(path);if e!=nil{return nil,e};var f File;if e=json.Unmarshal(b,&f);e!=nil{return nil,e}
	for i,l:=range f.TCP{
		if _,_,e=net.SplitHostPort(l.Listen);e!=nil{return nil,fmt.Errorf("tcp listener %d: invalid listen",i)}
		mode:=strings.ToLower(l.Mode)
		if mode=="static"{if _,_,e=net.SplitHostPort(l.Upstream);e!=nil{return nil,fmt.Errorf("tcp listener %d: invalid upstream",i)}
		}else if mode=="tls-sni"{if len(l.Targets)==0{return nil,fmt.Errorf("tcp listener %d: no SNI targets",i)};for _,t:=range l.Targets{if t.Domain==""{return nil,fmt.Errorf("empty SNI domain")};if _,_,e=net.SplitHostPort(t.Upstream);e!=nil{return nil,e}}
		}else{return nil,fmt.Errorf("tcp listener %d: mode must be static or tls-sni",i)}
	}
	for i,l:=range f.UDP{if _,_,e=net.SplitHostPort(l.Listen);e!=nil{return nil,e};if _,_,e=net.SplitHostPort(l.Upstream);e!=nil{return nil,fmt.Errorf("udp listener %d: invalid upstream",i)}}
	if len(f.TCP)+len(f.UDP)==0{return nil,fmt.Errorf("relay config has no listeners")};return &f,nil
}
