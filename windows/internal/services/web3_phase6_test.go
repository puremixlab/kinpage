package services

import "testing"

func TestBuildTipPaymentURI(t *testing.T) {
	uri, err := BuildTipPaymentURI("planetable.eth", "0.005")
	if err != nil {
		t.Fatal(err)
	}
	want := "ethereum:planetable.eth@1?value=5000000000000000"
	if uri != want {
		t.Fatalf("got %q, want %q", uri, want)
	}
	if _, err := BuildTipPaymentURI("not-an-address", "0.01"); err == nil {
		t.Fatal("expected error for invalid recipient")
	}
	if _, err := BuildTipPaymentURI("planetable.eth", "-1"); err == nil {
		t.Fatal("expected error for negative amount")
	}
}
