package main

import (
	"testing"

	"github.com/Tekindar666/ke/examples/rv/internal/artcheck"
)

func TestAssets(t *testing.T) {
	_, problems, err := artcheck.Check("assets", "art/na16.hex")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
