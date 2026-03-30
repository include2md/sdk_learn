package common

import "testing"

func TestOperationStatusTerminal(t *testing.T) {
	if IsTerminal(OperationAccepted) {
		t.Fatalf("accepted should not be terminal")
	}
	if !IsTerminal(OperationCompleted) {
		t.Fatalf("completed should be terminal")
	}
	if !IsTerminal(OperationFailed) {
		t.Fatalf("failed should be terminal")
	}
}
