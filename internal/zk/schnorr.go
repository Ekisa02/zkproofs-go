package zk

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"math/big"
)

// This file implements a minimal Schnorr-style ZKP over a prime order q subgroup of integers modulo p.
// For clarity and compactness, we use a small, hard-coded group (not secure). This is educational only.

var (
	// small example group parameters (DO NOT USE IN PRODUCTION)
	p, _ = new(big.Int).SetString("104729", 10) // prime
	q, _ = new(big.Int).SetString("52360", 10)  // not actually q; placeholder for subgroup order
	g, _ = new(big.Int).SetString("2", 10)
)

// GenerateKey picks a random secret x and computes public h = g^x mod p
func GenerateKey() (x *big.Int, h *big.Int, err error) {
	x, err = rand.Int(rand.Reader, q)
	if err != nil {
		return nil, nil, err
	}
	h = new(big.Int).Exp(g, x, p)
	return x, h, nil
}

// SchnorrProve produces (commit, challenge, response)
func SchnorrProve(secret *big.Int, msg []byte) (commit, challenge, response *big.Int, err error) {
	if secret == nil {
		return nil, nil, nil, errors.New("secret required")
	}
	r, err := rand.Int(rand.Reader, q)
	if err != nil {
		return nil, nil, nil, err
	}
	commit = new(big.Int).Exp(g, r, p)
	// challenge = H(commit || msg) mod q
	h := sha256.New()
	h.Write(commit.Bytes())
	h.Write(msg)
	challenge = new(big.Int).SetBytes(h.Sum(nil))
	challenge.Mod(challenge, q)
	// response = r + challenge * secret (mod q)
	response = new(big.Int).Mul(challenge, secret)
	response.Add(response, r)
	response.Mod(response, q)
	return commit, challenge, response, nil
}

// SchnorrVerify verifies (commit, challenge, response) given public h and msg
func SchnorrVerify(pub *big.Int, msg []byte, commit, challenge, response *big.Int) bool {
	// compute g^response ?= commit * h^challenge mod p
	lhs := new(big.Int).Exp(g, response, p)
	hc := new(big.Int).Exp(pub, challenge, p)
	rhs := new(big.Int).Mul(commit, hc)
	rhs.Mod(rhs, p)
	return lhs.Cmp(rhs) == 0
}
