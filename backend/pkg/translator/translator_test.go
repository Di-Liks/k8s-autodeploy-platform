package translator

import "testing"

func TestConvertComposeToK8s(t *testing.T) {
	out, err := ConvertComposeToK8s([]byte("services:\n  app:\n    image: nginx:alpine\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out == "" {
		t.Fatal("expected non-empty manifest output")
	}
}
