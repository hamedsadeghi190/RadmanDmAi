package instagramurl

import (
 "regexp"
 "strings"
)

var candidateURL = regexp.MustCompile(`https?://[^\s<>"']+`)

// Extract scans text and returns unique, validated Instagram post/Reel references in message order.
func Extract(text string) []Reference {
 matches:=candidateURL.FindAllString(text,-1)
 seen:=make(map[string]struct{},len(matches)); out:=make([]Reference,0,len(matches))
 for _,raw:=range matches {
  raw=strings.TrimRight(raw,".,!?;:)]}")
  ref,ok:=Detect(raw); if !ok { continue }
  if _,exists:=seen[ref.URL]; exists { continue }; seen[ref.URL]=struct{}{}
  out=append(out,ref)
 }
 return out
}
