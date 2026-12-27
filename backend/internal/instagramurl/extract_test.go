package instagramurl

import "testing"

func TestExtract(t *testing.T) {
 got:=Extract("Check https://www.instagram.com/p/ABC123/?igsh=abc and https://instagram.com/reel/XYZ_9/. Ignore https://example.com/p/no and duplicate https://instagram.com/p/ABC123/")
 if len(got)!=2 { t.Fatalf("got %d references, want 2: %#v",len(got),got) }
 if got[0].Shortcode!="ABC123" || got[1].Shortcode!="XYZ_9" { t.Fatalf("unexpected references: %#v",got) }
}
