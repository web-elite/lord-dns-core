package relay
import("bytes";"encoding/binary";"errors";"io";"net";"time")
const maxHelloBytes=65536
func readClientHello(c net.Conn)(string,[]byte,error){
	_ = c.SetReadDeadline(time.Now().Add(10*time.Second))
	var records,handshake []byte;needed:=4
	for len(handshake)<needed{
		var h [5]byte;if _,e:=io.ReadFull(c,h[:]);e!=nil{return "",nil,e}
		if h[0]!=22{return "",nil,errors.New("not TLS handshake")}
		n:=int(binary.BigEndian.Uint16(h[3:5]));if n==0||n>18432||len(records)+5+n>maxHelloBytes{return "",nil,errors.New("TLS hello too large")}
		p:=make([]byte,n);if _,e:=io.ReadFull(c,p);e!=nil{return "",nil,e}
		records=append(records,h[:]...);records=append(records,p...);handshake=append(handshake,p...)
		if len(handshake)>=4{if handshake[0]!=1{return "",nil,errors.New("not ClientHello")};needed=4+(int(handshake[1])<<16|int(handshake[2])<<8|int(handshake[3]));if needed>maxHelloBytes{return "",nil,errors.New("ClientHello too large")}}
	}
	_ = c.SetReadDeadline(time.Time{});name,e:=parseSNI(handshake[:needed]);return name,records,e
}
func parseSNI(h []byte)(string,error){
	if len(h)<4||h[0]!=1{return "",errors.New("invalid ClientHello")}
	n:=int(h[1])<<16|int(h[2])<<8|int(h[3]);if n>len(h)-4{return "",errors.New("truncated ClientHello")}
	b:=h[4:4+n];p:=2+32;if p>=len(b){return "",errors.New("truncated session")}
	s:=int(b[p]);p++;p+=s;if p+2>len(b){return "",errors.New("truncated ciphers")}
	c:=int(binary.BigEndian.Uint16(b[p:p+2]));p+=2+c;if p>=len(b){return "",errors.New("truncated compression")}
	z:=int(b[p]);p++;p+=z;if p+2>len(b){return "",errors.New("missing extensions")}
	x:=int(binary.BigEndian.Uint16(b[p:p+2]));p+=2;end:=p+x;if end>len(b){return "",errors.New("truncated extensions")}
	for p+4<=end{
		kind:=binary.BigEndian.Uint16(b[p:p+2]);size:=int(binary.BigEndian.Uint16(b[p+2:p+4]));p+=4;if p+size>end{return "",errors.New("bad extension")}
		if kind==0{ext:=b[p:p+size];if len(ext)<5{return "",errors.New("bad SNI")};list:=int(binary.BigEndian.Uint16(ext[:2]));if list+2>len(ext){return "",errors.New("bad SNI list")}
			i:=2;for i+3<=2+list{typ:=ext[i];ln:=int(binary.BigEndian.Uint16(ext[i+1:i+3]));i+=3;if i+ln>len(ext){return "",errors.New("bad SNI name")};if typ==0{return string(bytes.ToLower(ext[i:i+ln])),nil};i+=ln}
		};p+=size
	};return "",errors.New("SNI not present")
}
