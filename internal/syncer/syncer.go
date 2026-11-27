package syncer
import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"github.com/web-elite/lord-dns-core/internal/config"
)
type Updater struct {
	URL string
	Token string
	PublicKey ed25519.PublicKey
	CachePath string
	Interval time.Duration
	OnSnapshot func(*config.Snapshot)
	CurrentVersion func() int64
}
func (u *Updater) Run(ctx context.Context) {
	if u.Interval<=0 {u.Interval=60*time.Second}
	client:=&http.Client{Timeout:8*time.Second}
	if u.CachePath!="" && len(u.PublicKey)==ed25519.PublicKeySize && u.OnSnapshot!=nil {
		if s,e:=config.LoadCache(u.CachePath,u.PublicKey);e==nil{u.OnSnapshot(s)}
	}
	if strings.TrimSpace(u.URL)=="" || u.Token=="" || len(u.PublicKey)!=ed25519.PublicKeySize{return}
	u.syncOnce(ctx,client)
	t:=time.NewTicker(u.Interval);defer t.Stop()
	for {select {case <-ctx.Done():return;case <-t.C:u.syncOnce(ctx,client)}}
}
func (u *Updater) syncOnce(ctx context.Context,c *http.Client) {
	req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.URL,nil);if e!=nil{return}
	req.Header.Set("Authorization","Bearer "+u.Token);req.Header.Set("Accept","application/json")
	resp,e:=c.Do(req);if e!=nil{return};defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK{return}
	body,e:=io.ReadAll(io.LimitReader(resp.Body,2<<20));if e!=nil || len(body)==0 || len(body)>=2<<20{return}
	sig:=resp.Header.Get("X-Lord-Signature")
	if _,e=base64.StdEncoding.DecodeString(sig);e!=nil{return}
	s,e:=config.VerifyPayload(body,sig,u.PublicKey);if e!=nil{return}
	if u.CachePath!="" {if e=config.WriteCache(u.CachePath,body,sig);e!=nil{return}}
	if u.OnSnapshot!=nil{u.OnSnapshot(s)}
}
func ParsePublicKey(v string)(ed25519.PublicKey,error){
	raw,e:=base64.StdEncoding.DecodeString(strings.TrimSpace(v));if e!=nil{return nil,fmt.Errorf("decode public key: %w",e)}
	if len(raw)!=ed25519.PublicKeySize{return nil,fmt.Errorf("public key must decode to %d bytes",ed25519.PublicKeySize)}
	return ed25519.PublicKey(raw),nil
}
