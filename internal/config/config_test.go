package config
import "testing"
func TestRejectsNonIPOverride(t *testing.T){
	s:=&Snapshot{Rules:[]Rule{{Domain:"example.com",RecordType:"A",Action:"override",Value:"bad",Scope:"public",Enabled:true}}}
	if s.Validate()==nil{t.Fatal("expected invalid IP to be rejected")}
}
