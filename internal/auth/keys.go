// Package auth approves SSH public keys for explicit usernames.
package auth

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/crypto/ssh"
)

const maxKeyFileSize = 64 * 1024

type Authorizer struct{ root *os.Root }

// New confines key-file access to the configured directory.
func New(directory string) (*Authorizer, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, fmt.Errorf("open authorized keys directory: %w", err)
	}
	return &Authorizer{root: root}, nil
}

// Close releases the directory handle after the server stops.
func (a *Authorizer) Close() error { return a.root.Close() }

// ValidUsername limits persistent user identities to safe, lowercase file names.
func ValidUsername(user string) bool {
	if len(user) == 0 || len(user) > 64 {
		return false
	}
	for i, c := range user {
		if c >= 'a' && c <= 'z' {
			continue
		}
		if i > 0 && ((c >= '0' && c <= '9') || c == '_' || c == '-') {
			continue
		}
		return false
	}
	return true
}

// Allowed reads keys for the exact username on every new authentication.
// Options and certificates are rejected rather than silently ignoring their rules.
func (a *Authorizer) Allowed(user string, key ssh.PublicKey) (allowed bool) {
	if !ValidUsername(user) || key == nil {
		return false
	}
	if _, isCertificate := key.(*ssh.Certificate); isCertificate {
		return false
	}
	f, err := a.root.Open(user)
	if err != nil {
		return false
	}
	defer func() {
		if err := f.Close(); err != nil {
			allowed = false
		}
	}()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxKeyFileSize {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(f, maxKeyFileSize+1))
	if err != nil || len(data) > maxKeyFileSize {
		return false
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	matched := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		candidate, _, options, rest, err := ssh.ParseAuthorizedKey([]byte(line))
		if err != nil || len(options) > 0 || len(bytes.TrimSpace(rest)) > 0 {
			return false
		}
		if _, isCertificate := candidate.(*ssh.Certificate); isCertificate {
			return false
		}
		if bytes.Equal(candidate.Marshal(), key.Marshal()) {
			matched = true
		}
	}
	return scanner.Err() == nil && matched
}
