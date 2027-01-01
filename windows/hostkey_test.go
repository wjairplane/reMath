package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"golang.org/x/crypto/ssh"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

func TestHostTrustBeforePassword(t *testing.T) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	var received atomic.Int32
	config := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if c.User() == "root" && string(p) == "fixture" {
			received.Add(1)
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	for _, approve := range []bool{false, true} {
		done := make(chan struct{})
		go func() {
			defer close(done)
			c, e := listener.Accept()
			if e != nil {
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(5 * time.Second))
			ssh.NewServerConn(c, config)
		}()
		client, e := connectAddress(listener.Addr().String(), "fixture", func(key string) bool {
			return approve && key == ssh.FingerprintSHA256(signer.PublicKey())
		})
		if client != nil {
			client.Close()
		}
		<-done
		if (e == nil) != approve || (received.Load() == 1) != approve {
			t.Fatal(approve, e, received.Load())
		}
	}
}
