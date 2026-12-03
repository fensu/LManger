package crypto

import (
	"testing"
)

func TestCipherRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c, err := NewCipher(dir)
	if err != nil {
		t.Fatalf("NewCipher failed: %v", err)
	}

	secret := "s3cr3t-ssh-p@ssword!"
	enc, err := c.Encrypt(secret)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if enc == secret {
		t.Fatalf("ciphertext should not equal plaintext")
	}

	dec, err := c.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if dec != secret {
		t.Fatalf("expected %q, got %q", secret, dec)
	}

	// Reload from same directory to ensure persistence
	c2, err := NewCipher(dir)
	if err != nil {
		t.Fatalf("reload NewCipher failed: %v", err)
	}
	dec2, err := c2.Decrypt(enc)
	if err != nil || dec2 != secret {
		t.Fatalf("reload Decrypt failed: got %q, err=%v", dec2, err)
	}
}
