package relay
import("context";"io";"log";"net";"strings";"sync";"sync/atomic";"time")
type udpSession struct{conn *net.UDPConn;last atomic.Int64}
func Run(ctx context.Context,path string)error{
	f,e:=Load(path);if e!=nil{return e}
	for _,l:=range f.TCP{x:=l;go runTCP(ctx,x)}
	for _,l:=range f.UDP{x:=l;go runUDP(ctx,x)}
	<-ctx.Done();return nil
}
func runTCP(ctx context.Context,cfg TCPListener){
	ln,e:=net.Listen("tcp",cfg.Listen);if e!=nil{log.Printf("relay TCP %s: %v",cfg.Listen,e);return};defer ln.Close()
	go func(){<-ctx.Done();_ = ln.Close()}();log.Printf("relay TCP %s mode=%s",cfg.Listen,cfg.Mode)
	semaphore:=make(chan struct{},128)
	for{c,e:=ln.Accept();if e!=nil{if ctx.Err()!=nil{return};continue};select{case semaphore<-struct{}{}:go func(conn net.Conn){defer func(){<-semaphore}();handleTCP(conn,cfg)}(c);default:_=c.Close()}}
}
func handleTCP(client net.Conn,cfg TCPListener){
	defer client.Close();target:=cfg.Upstream;var pre []byte
	if cfg.Mode=="tls-sni"{name,hello,e:=readClientHello(client);if e!=nil{return};pre=hello;target=selectTarget(cfg.Targets,name);if target==""{return}}
	server,e:=net.DialTimeout("tcp",target,8*time.Second);if e!=nil{return};defer server.Close()
	if len(pre)>0{if _,e=server.Write(pre);e!=nil{return}}
	var wg sync.WaitGroup;wg.Add(2)
	go func(){defer wg.Done();_,_=io.Copy(server,client);if c,ok:=server.(*net.TCPConn);ok{_ = c.CloseWrite()}}()
	go func(){defer wg.Done();_,_=io.Copy(client,server);if c,ok:=client.(*net.TCPConn);ok{_ = c.CloseWrite()}}()
	wg.Wait()
}
func selectTarget(targets []Target,name string)string{
	name=strings.TrimSuffix(strings.ToLower(name),".");best:=-1;selected:=""
	for _,t:=range targets{d:=strings.TrimSuffix(strings.ToLower(t.Domain),".");match:=name==d||(t.IncludeSubdomains&&strings.HasSuffix(name,"."+d));if match&&len(d)>best{best=len(d);selected=t.Upstream}}
	return selected
}
func runUDP(ctx context.Context,cfg UDPListener){
	local,e:=net.ResolveUDPAddr("udp",cfg.Listen);if e!=nil{log.Printf("UDP listener: %v",e);return}
	target,e:=net.ResolveUDPAddr("udp",cfg.Upstream);if e!=nil{log.Printf("UDP upstream: %v",e);return}
	ln,e:=net.ListenUDP("udp",local);if e!=nil{log.Printf("UDP listen: %v",e);return};defer ln.Close()
	go func(){<-ctx.Done();_ = ln.Close()}()
	sessions:=map[string]*udpSession{};buf:=make([]byte,65535);log.Printf("relay UDP %s -> %s",cfg.Listen,cfg.Upstream)
	for{
		_ = ln.SetReadDeadline(time.Now().Add(time.Second));n,client,e:=ln.ReadFromUDP(buf)
		if e!=nil{if ctx.Err()!=nil{return};if ne,ok:=e.(net.Error);ok&&ne.Timeout(){for k,s:=range sessions{if time.Since(time.Unix(0,s.last.Load()))>90*time.Second{_ = s.conn.Close();delete(sessions,k)}}};continue}
		key:=client.String();s:=sessions[key]
		if s==nil{if len(sessions)>=2048{continue};conn,e:=net.DialUDP("udp",nil,target);if e!=nil{continue};s=&udpSession{conn:conn};sessions[key]=s
			go func(addr *net.UDPAddr,x *udpSession){b:=make([]byte,65535);for{_ = x.conn.SetReadDeadline(time.Now().Add(90*time.Second));count,e:=x.conn.Read(b);if e!=nil{return};_,_=ln.WriteToUDP(b[:count],addr);x.last.Store(time.Now().UnixNano())}}(client,s)
		}
		s.last.Store(time.Now().UnixNano());_,_=s.conn.Write(buf[:n])
	}
}
