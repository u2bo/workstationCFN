package identity

import "testing"

func TestAESGCMSecretCodecRoundTripAndRejectsPlaintext(t *testing.T) {
	codec := NewAESGCMSecretCodec("test-secret")
	encoded, err := codec.Encode("client-secret")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if encoded == "" || encoded == "client-secret" {
		t.Fatalf("encoded secret should be encrypted, got %q", encoded)
	}
	decoded, err := codec.Decode(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded != "client-secret" {
		t.Fatalf("decoded=%q, want client-secret", decoded)
	}
	if _, err := codec.Decode("client-secret"); err == nil {
		t.Fatal("expected plaintext secret to be rejected")
	}
}
