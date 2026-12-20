package hook

import (
	"strings"
	"testing"
	"testing/iotest"
)

const preview = "state=done:app=ClawChat:id=clawchat/42/7:title=Um9vbQ==:msg=SGVsbG8gz4A="

func TestBellFraming(t *testing.T) {
	stream := statusPrefix + preview + "\x1b\\" + tabbyOSCPrefix + "busy;1\a" + statusPrefixDCS + preview + "\x1b\x1b\\" + statusPrefix + preview + "\a"
	var bells, other int
	scanOSCStream(iotest.OneByteReader(strings.NewReader(stream)), func(p, s string) {
		if p == statusPrefix {
			title, msg, ok := bellPreview(s)
			if !ok || title != "Room" || msg != "Hello π" {
				t.Fatal("preview mismatch")
			}
			bells++
		} else if p == tabbyOSCPrefix {
			other++
		}
	})
	if bells != 2 || other != 1 {
		t.Fatalf("bells=%d other=%d", bells, other)
	}
}
func TestBellReject(t *testing.T) {
	for _, s := range []string{preview + ":app=x", strings.Replace(preview, "done", "busy", 1), strings.Replace(preview, "ClawChat", "Other", 1), preview + "!", "app=ClawChat:state=done:msg=AA==", "app=ClawChat:state=done:msg=" + strings.Repeat("YWFh", 41)} {
		if _, _, ok := bellPreview(s); ok {
			t.Error("unexpected preview")
		}
	}
}
