package media

import (
 "context"
 "testing"
)

func TestValidateMediaURLRejectsUntrustedTargets(t *testing.T){
 cases:=[]string{
  "http://lookaside.fbsbx.com/file.jpg",
  "https://example.com/file.jpg",
  "https://127.0.0.1/file.jpg",
  "https://user:pass@lookaside.fbsbx.com/file.jpg",
  "https://lookaside.fbsbx.com:8443/file.jpg",
 }
 for _,raw:=range cases{if err:=validateMediaURL(context.Background(),raw);err==nil{t.Errorf("accepted unsafe URL %q",raw)}}
}
