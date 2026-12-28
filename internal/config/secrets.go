package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/zalando/go-keyring"
)

// KeyringService is the name ApiWitness secrets are stored under in the keyring
// of the system: Windows Credential Manager, the macOS keychain or a Secret
// Service on Linux.
const KeyringService = "ApiWitness"

// ErrSecretNotFound says that a secret reference points at nothing.
var ErrSecretNotFound = errors.New("secret not found")

// Keyring stores named secrets.
type Keyring interface {
	Get(name string) (string, error)
	Set(name, value string) error
	Delete(name string) error
}

// Secrets turns secret references into values. Its errors name the reference
// and never a value.
type Secrets struct {
	Keyring Keyring
	// LookupEnv reads an environment variable; nil means os.LookupEnv.
	LookupEnv func(name string) (string, bool)
}

// Resolve returns the value of an env:NAME or keyring:name reference. An empty
// value counts as missing.
func (s Secrets) Resolve(reference string) (string, error) {
	// Anything else may be a literal secret, so it is not repeated.
	if !secretReference.MatchString(reference) {
		return "", errors.New("not a secret reference; use env:NAME or keyring:name")
	}
	kind, name, _ := strings.Cut(reference, ":")

	var value string
	switch kind {
	case "env":
		lookup := s.LookupEnv
		if lookup == nil {
			lookup = os.LookupEnv
		}
		value, _ = lookup(name)
	default:
		if s.Keyring == nil {
			return "", fmt.Errorf("resolve %s: no keyring is available", reference)
		}
		var err error
		if value, err = s.Keyring.Get(name); err != nil {
			return "", fmt.Errorf("resolve %s: %w", reference, err)
		}
	}
	if value == "" {
		return "", fmt.Errorf("resolve %s: %w", reference, ErrSecretNotFound)
	}
	return value, nil
}

// SystemKeyring is the keyring of the operating system.
type SystemKeyring struct{}

// Get returns a stored secret.
func (SystemKeyring) Get(name string) (string, error) {
	value, err := keyring.Get(KeyringService, name)
	if err != nil {
		return "", keyringError("read", name, err)
	}
	return value, nil
}

// Set stores a secret, replacing any under the same name.
func (SystemKeyring) Set(name, value string) error {
	if err := keyring.Set(KeyringService, name, value); err != nil {
		return keyringError("store", name, err)
	}
	return nil
}

// Delete removes a secret.
func (SystemKeyring) Delete(name string) error {
	if err := keyring.Delete(KeyringService, name); err != nil {
		return keyringError("delete", name, err)
	}
	return nil
}

func keyringError(action, name string, err error) error {
	if errors.Is(err, keyring.ErrNotFound) {
		err = ErrSecretNotFound
	} else {
		err = fmt.Errorf("the keyring of the system is not available, or give env:NAME instead: %w", err)
	}
	return fmt.Errorf("%s keyring secret %q: %w", action, name, err)
}

// MemoryKeyring keeps secrets in memory, for tests.
type MemoryKeyring struct {
	mu      sync.Mutex
	secrets map[string]string
}

// Get returns a stored secret.
func (m *MemoryKeyring) Get(name string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.secrets[name]
	if !ok {
		return "", ErrSecretNotFound
	}
	return value, nil
}

// Set stores a secret.
func (m *MemoryKeyring) Set(name, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.secrets == nil {
		m.secrets = map[string]string{}
	}
	m.secrets[name] = value
	return nil
}

// Delete removes a secret.
func (m *MemoryKeyring) Delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.secrets[name]; !ok {
		return ErrSecretNotFound
	}
	delete(m.secrets, name)
	return nil
}
