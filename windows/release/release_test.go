package release

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestValidation(t *testing.T) {
	raw, err := os.ReadFile("../../releases/rm2-329.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	var env Envelope
	if err = json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	env.Payload[0] ^= 1
	tampered, _ := json.Marshal(env)
	for _, b := range [][]byte{tampered, raw[:len(raw)/2], append(raw, bytes.Repeat([]byte(" "), maxBytes)...)} {
		if _, err = Decode(b); err == nil {
			t.Fatal("accepted damaged package")
		}
	}
	for _, change := range []func(*Package){
		func(q *Package) { q.Revision = Minimum - 1 },
		func(q *Package) { q.Pen = nil },
		func(q *Package) { q.Worker = "" },
		func(q *Package) { q.Control = nil },
		func(q *Package) { q.Menu = "" },
	} {
		q := p
		change(&q)
		payload, _ := json.Marshal(q)
		b, _ := json.Marshal(Envelope{Digest: fmt.Sprintf("%x", sha256.Sum256(payload)), Payload: payload})
		if _, err = Decode(b); err == nil {
			t.Fatal("accepted incompatible package")
		}
	}
}

func TestLive(t *testing.T) {
	if os.Getenv("REMATH_LIVE_TEST") != "1" {
		t.Skip("opt-in GitHub test")
	}
	p, e := Latest()
	if e != nil {
		t.Fatal(e)
	}
	t.Log("GitHub channel", Version(p.Revision))
}
