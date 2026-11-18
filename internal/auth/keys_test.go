package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"
)

func newKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	public, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestValidUsername(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		allowed bool
	}{
		{"alice", true}, {"alice-2_test", true}, {"../alice", false}, {"Alice", false}, {"", false}, {"2alice", false}, {"alice/bob", false}, {"åke", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidUsername(tt.name); got != tt.allowed {
				t.Fatalf("ValidUsername = %v", got)
			}
		})
	}
}

func TestAuthorizerAllowed(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	key, other := newKey(t), newKey(t)
	a, err := New(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := a.Close(); err != nil {
			t.Error(err)
		}
	})
	keyLine := string(ssh.MarshalAuthorizedKey(key))
	for _, tt := range []struct {
		name, contents, user string
		key                  ssh.PublicKey
		allowed              bool
	}{
		{"approved key", keyLine, "alice", key, true},
		{"wrong key", keyLine, "alice", other, false},
		{"username impersonation", keyLine, "bob", key, false},
		{"path traversal", keyLine, "../alice", key, false},
		{"comments and blanks", "# keys\n\n" + keyLine, "alice", key, true},
		{"key rotation", string(ssh.MarshalAuthorizedKey(other)), "alice", key, false},
		{"key options", "from=\"127.0.0.1\" " + keyLine, "alice", key, false},
		{"malformed tail", keyLine + "invalid\n", "alice", key, false},
		{"empty file", "", "alice", key, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(directory, "alice"), []byte(tt.contents), 0600); err != nil {
				t.Fatal(err)
			}
			if got := a.Allowed(tt.user, tt.key); got != tt.allowed {
				t.Fatalf("Allowed = %v", got)
			}
		})
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte(keyLine), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(directory, "escape")); err != nil {
		t.Fatal(err)
	}
	if a.Allowed("escape", key) {
		t.Fatal("accepted a key outside the authorized directory")
	}
}
