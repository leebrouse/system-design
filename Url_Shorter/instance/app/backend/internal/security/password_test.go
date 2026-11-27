package security_test

import (
	"strings"
	"testing"

	"shortlink/internal/security"
)

func TestPasswordHashCanOnlyBeVerifiedByOriginalPassword(t *testing.T) {
	const password = "correct horse battery staple"

	encoded, err := security.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if strings.Contains(encoded, password) {
		t.Fatal("HashPassword() contains the plaintext password")
	}
	if !strings.HasPrefix(encoded, "$argon2id$") {
		t.Fatalf("HashPassword() = %q, want Argon2id PHC format", encoded)
	}
	if !security.VerifyPassword(encoded, password) {
		t.Fatal("VerifyPassword() = false for the original password")
	}
	if security.VerifyPassword(encoded, "wrong password") {
		t.Fatal("VerifyPassword() = true for the wrong password")
	}
}
