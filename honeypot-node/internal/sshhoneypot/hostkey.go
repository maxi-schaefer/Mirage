package sshhoneypot

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"

	gossh "golang.org/x/crypto/ssh"
)

// ensureHostKey creates a persistent ed25519 SSH host key at path if one
// doesn't already exist. A stable host key matters here: attackers (and
// their tooling) sometimes flag/skip hosts whose key changes between scans,
// which would make the honeypot easier to fingerprint as ephemeral/fake.
func ensureHostKey(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil // already exists
	}

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generating key: %w", err)
	}

	block, err := gossh.MarshalPrivateKey(priv, "")
	if err != nil {
		return fmt.Errorf("marshaling private key: %w", err)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("creating key file: %w", err)
	}
	defer f.Close()

	return pem.Encode(f, block)
}
