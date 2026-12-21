package worker

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/zalando/go-keyring"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// Where a Worker keeps its private key (ADR-009 C-3, ADR-011).
const (
	// StorageOS is the keychain of the operating system: Keychain on
	// macOS, the Secret Service on a Linux desktop.
	StorageOS = "os"
	// StorageFile is a file only its owner can read. It is what a Linux
	// machine without a desktop session has. The Worker reports it as weak
	// protection.
	StorageFile = "file"
	// StorageAuto tries the OS keychain and falls back to a file.
	StorageAuto = "auto"

	keyringService = "aeos-worker"
	keyFileSuffix  = ".key"
)

// KeyStore keeps the PKCS#8 encoding of a private key under an id.
type KeyStore interface {
	Kind() string
	Put(id string, pkcs8 []byte) error
	Get(id string) ([]byte, error)
	Delete(id string) error
}

// Capability is the capability id a Worker reports for a key storage.
func Capability(storage string) string {
	if storage == StorageOS {
		return workerproto.CapabilityKeyOS
	}
	return workerproto.CapabilityKeyWeak
}

var keyIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// keychain is the keychain of the operating system. Tests put a faulty
// one here; nothing else writes it.
var keychain KeyStore = osKeyStore{}

// openKeyStore returns the store an enrollment recorded.
func openKeyStore(storage, dir string) (KeyStore, error) {
	switch storage {
	case StorageOS:
		return keychain, nil
	case StorageFile:
		return fileKeyStore{dir: dir}, nil
	}
	return nil, fmt.Errorf("worker: unknown key storage %q", storage)
}

// chooseKeyStore returns the store for a new key and puts the key in it.
// With StorageAuto the OS keychain is used when it takes the key and gives
// it back, and the file otherwise.
func chooseKeyStore(storage, dir, id string, pkcs8 []byte) (KeyStore, error) {
	switch storage {
	case StorageOS, StorageFile:
		store, _ := openKeyStore(storage, dir)
		if err := store.Put(id, pkcs8); err != nil {
			return nil, err
		}
		return store, nil
	case StorageAuto, "":
		if err := keychain.Put(id, pkcs8); err == nil {
			if back, err := keychain.Get(id); err == nil && string(back) == string(pkcs8) {
				return keychain, nil
			}
			// A keychain that takes a key and does not give it back must
			// not keep a copy of the key this Worker goes on to use. One
			// that does not let it go either is said, and the key is not
			// used (the fifth review's M-10).
			if keychain.Delete(id) != nil {
				return nil, &LeftCredentials{
					Err:  errors.New("worker: the OS keychain took the key and did not give it back; use --key-storage file"),
					Left: []LeftCredential{{Kind: StorageOS, KeyID: id}},
				}
			}
		}
		file := fileKeyStore{dir: dir}
		if err := file.Put(id, pkcs8); err != nil {
			return nil, err
		}
		return file, nil
	}
	return nil, fmt.Errorf("worker: key storage must be %s, %s or %s", StorageAuto, StorageOS, StorageFile)
}

// osKeyStore keeps the key in the keychain of the operating system.
type osKeyStore struct{}

func (osKeyStore) Kind() string { return StorageOS }

func (osKeyStore) Put(id string, pkcs8 []byte) error {
	if !keyIDPattern.MatchString(id) {
		return errors.New("worker: malformed key id")
	}
	if err := keyring.Set(keyringService, id, base64.StdEncoding.EncodeToString(pkcs8)); err != nil {
		// The library's error may describe the keychain, never the key.
		return fmt.Errorf("worker: the OS keychain did not take the key: %w", err)
	}
	return nil
}

func (osKeyStore) Get(id string) ([]byte, error) {
	if !keyIDPattern.MatchString(id) {
		return nil, errors.New("worker: malformed key id")
	}
	encoded, err := keyring.Get(keyringService, id)
	if err != nil {
		return nil, fmt.Errorf("worker: the OS keychain did not return the key: %w", err)
	}
	pkcs8, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errors.New("worker: the key in the OS keychain is damaged")
	}
	return pkcs8, nil
}

func (osKeyStore) Delete(id string) error {
	if !keyIDPattern.MatchString(id) {
		return errors.New("worker: malformed key id")
	}
	if err := keyring.Delete(keyringService, id); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("worker: the OS keychain did not delete the key: %w", err)
	}
	return nil
}

// fileKeyStore keeps the key in a file in the state directory that only
// its owner can read.
type fileKeyStore struct{ dir string }

func (fileKeyStore) Kind() string { return StorageFile }

func (s fileKeyStore) path(id string) (string, error) {
	if !keyIDPattern.MatchString(id) {
		return "", errors.New("worker: malformed key id")
	}
	return filepath.Join(s.dir, id+keyFileSuffix), nil
}

func (s fileKeyStore) Put(id string, pkcs8 []byte) error {
	path, err := s.path(id)
	if err != nil {
		return err
	}
	return keyfile.Create(path, pkcs8)
}

func (s fileKeyStore) Get(id string) ([]byte, error) {
	path, err := s.path(id)
	if err != nil {
		return nil, err
	}
	return keyfile.Read(path)
}

func (s fileKeyStore) Delete(id string) error {
	path, err := s.path(id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("worker: delete the key file: %w", err)
	}
	return nil
}
