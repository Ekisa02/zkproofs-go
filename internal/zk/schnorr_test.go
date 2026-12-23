package zk

import (
	"testing"
)

func TestSchnorrProveVerify(t *testing.T) {
	x, h, err := GenerateKey()
	if err != nil { t.Fatalf("gen: %v", err) }
	msg := []byte("hello")
	commit, challenge, response, err := SchnorrProve(x, msg)
	if err != nil { t.Fatalf("prove: %v", err) }
	if !SchnorrVerify(h, msg, commit, challenge, response) {
		t.Fatal("verify failed")
	}
}
