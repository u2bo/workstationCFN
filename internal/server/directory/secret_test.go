package directory

import (
	"strings"
	"testing"
)

func TestAESGCMSecretCodecRoundTrip(t *testing.T) {
	codec := NewAESGCMSecretCodec("directory-secret")

	encoded, err := codec.Encode("bind-password")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if encoded == "" {
		t.Fatal("expected encoded secret")
	}
	if strings.Contains(encoded, "bind-password") {
		t.Fatalf("encoded secret contains plaintext: %q", encoded)
	}

	decoded, err := codec.Decode(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded != "bind-password" {
		t.Fatalf("decoded=%q, want bind-password", decoded)
	}
}

func TestAESGCMSecretCodecKeepsEmptySecretEmpty(t *testing.T) {
	codec := NewAESGCMSecretCodec("directory-secret")

	encoded, err := codec.Encode("")
	if err != nil {
		t.Fatalf("encode empty: %v", err)
	}
	if encoded != "" {
		t.Fatalf("encoded empty=%q, want empty", encoded)
	}

	decoded, err := codec.Decode("")
	if err != nil {
		t.Fatalf("decode empty: %v", err)
	}
	if decoded != "" {
		t.Fatalf("decoded empty=%q, want empty", decoded)
	}
}

func TestAESGCMSecretCodecRejectsMalformedSecret(t *testing.T) {
	codec := NewAESGCMSecretCodec("directory-secret")

	if _, err := codec.Decode("not-a-v1-secret"); err == nil {
		t.Fatal("expected malformed secret error")
	}
	if _, err := codec.Decode("v1:not-base64"); err == nil {
		t.Fatal("expected invalid base64 secret error")
	}
}
