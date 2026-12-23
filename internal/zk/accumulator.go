package zk

import (
	"crypto/sha256"
	"encoding/hex"
)

// Simple (non-cryptographic) accumulator: maintain SHA256-based product-like accumulator over strings.
// This is a toy example to demonstrate commit/prove/verify patterns.

type Accumulator struct {
	state string
}

func NewAccumulator() *Accumulator {
	return &Accumulator{state: ""}
}

func (a *Accumulator) Add(item string) {
	h := sha256.Sum256([]byte(a.state + "|" + item))
	a.state = hex.EncodeToString(h[:])
}

func (a *Accumulator) State() string { return a.state }

// Membership proof: for this simple accumulator we emit the prior state; verification recomputes.
func (a *Accumulator) ProveAdd(prevState, item, resultState string) bool {
	h := sha256.Sum256([]byte(prevState + "|" + item))
	return hex.EncodeToString(h[:]) == resultState
}
