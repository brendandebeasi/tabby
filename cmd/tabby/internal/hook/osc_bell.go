package hook

import (
	"context"
	"encoding/base64"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const statusPrefix = "\x1b]7501;"
const statusPrefixDCS = "\x1b" + statusPrefix

// Only raw ClawChat completion reports from a deliberately enabled pane.
// DCS passthrough packets already have a terminal recipient.
func bellPreview(payload string) (string, string, bool) {
	if len(payload) > oscMaxPending {
		return "", "", false
	}
	fields := map[string]string{}
	for _, item := range strings.Split(payload, ":") {
		key, val, ok := strings.Cut(item, "=")
		if _, dup := fields[key]; !ok || dup {
			return "", "", false
		}
		fields[key] = val
	}
	if fields["state"] != "done" || fields["app"] != "ClawChat" {
		return "", "", false
	}
	decode := func(v string, limit int) (string, bool) {
		b, err := base64.StdEncoding.Strict().DecodeString(v)
		if err != nil || !utf8.Valid(b) || utf8.RuneCount(b) > limit || strings.IndexFunc(string(b), func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			return "", false
		}
		return string(b), true
	}
	title, ok := decode(fields["title"], 48)
	if !ok {
		return "", "", false
	}
	if title == "" {
		title = "Claw Chat"
	}
	msg, ok := decode(fields["msg"], 120)
	return title, msg, ok && strings.TrimSpace(msg) != ""
}

func newBellForwarder(path string) func(string) {
	if !filepath.IsAbs(path) {
		return func(string) {}
	}
	// Never hold up the pane reader on a slow relay. Limit bursts and backlog.
	type note struct{ title, msg string }
	queue := make(chan note, 4)
	go func() {
		for n := range queue {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			cmd := exec.CommandContext(ctx, path, "-state", "attention", "-title", n.title, "--", n.msg)
			_ = cmd.Run()
			cancel()
			time.Sleep(time.Second)
		}
	}()
	return func(payload string) {
		title, msg, ok := bellPreview(payload)
		if ok {
			select {
			case queue <- note{title, msg}:
			default:
			}
		}
	}
}
