package settings

import "testing"

func TestValidSettings(t *testing.T) {
	tests := []struct { name string; input updateRequest; want bool }{
		{"english defaults", updateRequest{Locale:"en", Theme:"system", MediaRetentionDays:90}, true},
		{"persian dark", updateRequest{Locale:"fa", Theme:"dark", MediaRetentionDays:365}, true},
		{"unsupported locale", updateRequest{Locale:"de", Theme:"dark", MediaRetentionDays:90}, false},
		{"unsupported theme", updateRequest{Locale:"en", Theme:"auto", MediaRetentionDays:90}, false},
		{"zero retention", updateRequest{Locale:"en", Theme:"light", MediaRetentionDays:0}, false},
		{"retention upper bound", updateRequest{Locale:"en", Theme:"light", MediaRetentionDays:3651}, false},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) { if got:=valid(tt.input); got!=tt.want { t.Fatalf("valid()=%v want %v",got,tt.want) } }) }
}
