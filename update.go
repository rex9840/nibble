package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

const releases = "https://github.com/rex9840/nibble/releases/latest/download"

// asset is the release file built for this system.
func asset() string {
	name := "nibble-" + strings.Replace(runtime.GOOS, "darwin", "macos", 1) + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func fetchFile(url string) ([]byte, error) {
	res, err := (&http.Client{Timeout: 2 * time.Minute}).Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 100<<20))
}

// update replaces the program at exe with the latest release, if it differs,
// and returns a few words for the speech bubble. Nothing changes on any error.
func update(base, exe string) string {
	fail := func(err error) string {
		log.Println("update:", err)
		return "update failed"
	}
	sums, err := fetchFile(base + "/SHA256SUMS")
	if err != nil {
		return fail(err)
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == asset() {
			want = f[0]
		}
	}
	if want == "" {
		return "no build here"
	}
	hash := func(b []byte) string {
		h := sha256.Sum256(b)
		return hex.EncodeToString(h[:])
	}
	old, err := os.ReadFile(exe)
	if err != nil {
		return fail(err)
	}
	if hash(old) == want {
		return "up to date"
	}
	b, err := fetchFile(base + "/" + asset())
	if err != nil {
		return fail(err)
	}
	if hash(b) != want {
		return fail(fmt.Errorf("checksum mismatch"))
	}
	if err := os.WriteFile(exe+".new", b, 0o755); err != nil {
		return fail(err)
	}
	if runtime.GOOS == "windows" { // a running program can be renamed, not overwritten
		os.Remove(exe + ".old")
		if err := os.Rename(exe, exe+".old"); err != nil {
			return fail(err)
		}
	}
	if err := os.Rename(exe+".new", exe); err != nil {
		if runtime.GOOS == "windows" {
			os.Rename(exe+".old", exe) // put it back
		}
		return fail(err)
	}
	if now, err := os.ReadFile(exe); err != nil || !bytes.Equal(now, b) {
		return fail(fmt.Errorf("%s did not take the new version: %v", exe, err))
	}
	return "now reopen me"
}

// startUpdate runs update in the background; Update shows the answer.
func (g *game) startUpdate() {
	if g.updated != nil {
		return // one at a time
	}
	exe, err := os.Executable()
	if err != nil {
		log.Println("update:", err)
		g.say("update failed")
		return
	}
	done := make(chan string, 1)
	g.updated = done
	g.say("checking...")
	go func() { done <- update(releases, exe) }()
}

func (g *game) say(words string) { g.said, g.saidUntil = words, g.frame+300 }
