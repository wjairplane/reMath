// Package release reads the public ARMv7 reMath update channel.
package release

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const Minimum = 40300
const maxBytes = 2 << 20
const feed = "https://raw.githubusercontent.com/wjairplane/reMath/main/releases/rm2-329.json"

type Package struct {
	Revision     int
	Pen, Control []byte
	Menu, Worker string
}
type Envelope struct {
	Digest  string
	Payload []byte
}

func Download() ([]byte, error) {
	client := http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(feed)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
}

func Decode(raw []byte) (Package, error) {
	var env Envelope
	var p Package
	bad := errors.New("invalid reMath release")
	if len(raw) > maxBytes || json.Unmarshal(raw, &env) != nil || fmt.Sprintf("%x", sha256.Sum256(env.Payload)) != env.Digest || json.Unmarshal(env.Payload, &p) != nil {
		return p, bad
	}
	if p.Revision < Minimum || p.Revision > 999999 || len(p.Pen) < 52 || !bytes.Equal(p.Pen[:6], []byte("\x7fELF\x01\x01")) || p.Pen[18] != 40 || p.Pen[19] != 0 || !bytes.HasPrefix(p.Control, []byte("#!/bin/sh\n")) || !strings.Contains(p.Menu, "__REMATH_WRITER__") || !strings.Contains(p.Worker, "remathWriter") {
		return p, bad
	}
	return p, nil
}

func Version(n int) string { return fmt.Sprintf("%d.%d.%d", n/10000, n/100%100, n%100) }

func Latest() (Package, error) {
	raw, err := Download()
	if err != nil {
		return Package{}, err
	}
	return Decode(raw)
}
