package config
import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)
type cachedEnvelope struct {
	Payload string `json:"payload"`
	Signature string `json:"signature"`
}
func VerifyPayload(payload []byte, signatureB64 string, pub ed25519.PublicKey) (*Snapshot,error) {
	sig,err:=base64.StdEncoding.DecodeString(signatureB64)
	if err!=nil || len(pub)!=ed25519.PublicKeySize || !ed25519.Verify(pub,payload,sig) { return nil,errors.New("configuration signature verification failed") }
	var snap Snapshot
	if err=json.Unmarshal(payload,&snap); err!=nil { return nil,err }
	if err=snap.Validate(); err!=nil { return nil,err }
	return &snap,nil
}
func WriteCache(path string,payload []byte,signature string) error {
	body,err:=json.Marshal(cachedEnvelope{Payload:base64.StdEncoding.EncodeToString(payload),Signature:signature})
	if err!=nil{return err}
	if err=os.MkdirAll(filepath.Dir(path),0750);err!=nil{return err}
	tmp:=path+".tmp"
	f,err:=os.OpenFile(tmp,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0600);if err!=nil{return err}
	if _,err=f.Write(body);err==nil{err=f.Sync()}
	closeErr:=f.Close();if err==nil{err=closeErr}
	if err!=nil{_ = os.Remove(tmp);return err}
	return os.Rename(tmp,path)
}
func LoadCache(path string,pub ed25519.PublicKey)(*Snapshot,error){
	body,err:=os.ReadFile(path);if err!=nil{return nil,err}
	var env cachedEnvelope
	if err=json.Unmarshal(body,&env);err!=nil{return nil,err}
	payload,err:=base64.StdEncoding.DecodeString(env.Payload);if err!=nil{return nil,err}
	return VerifyPayload(payload,env.Signature,pub)
}
