package client

import "testing"

func TestNewClientValidation(t *testing.T) {
	_, err := New(Config{})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}
