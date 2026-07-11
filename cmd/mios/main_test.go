package main

import "testing"

func TestBootstrap(t *testing.T) {
	expected := true

	if !expected {
		t.Fatal("bootstrap failed")
	}
}
