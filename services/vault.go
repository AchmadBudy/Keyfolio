package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"

	"app/models"
)

var ErrLocked = errors.New("vault key unavailable or data invalid")

type Keyring struct {
	active string
	keys   map[string]cipher.AEAD
}

func newKeyring(value string) Keyring {
	ring := Keyring{keys: make(map[string]cipher.AEAD)}
	for _, encoded := range strings.Split(value, ",") {
		key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
		if err != nil || len(key) != 32 {
			return Keyring{}
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return Keyring{}
		}
		aead, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return Keyring{}
		}
		version := fmt.Sprintf("%x", sha256.Sum256(key))
		if ring.active == "" {
			ring.active = version
		}
		ring.keys[version] = aead
	}
	return ring
}

func (k Keyring) Ready() bool { return k.active != "" }

func (k Keyring) Seal(data []byte, label string) (string, string, error) {
	if !k.Ready() {
		return "", "", ErrLocked
	}
	encrypted := k.keys[k.active].Seal(nil, nil, data, []byte(label))
	return k.active, base64.StdEncoding.EncodeToString(encrypted), nil
}

func (k Keyring) Open(version, encoded, label string) ([]byte, error) {
	aead := k.keys[version]
	data, err := base64.StdEncoding.DecodeString(encoded)
	if aead == nil || err != nil || len(data) < aead.Overhead() {
		return nil, ErrLocked
	}
	plain, err := aead.Open(nil, nil, data, []byte(label))
	if err != nil {
		return nil, ErrLocked
	}
	return plain, nil
}

func (k Keyring) Generate(owner int64, name string) (models.SSHKey, error) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return models.SSHKey{}, err
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		return models.SSHKey{}, err
	}
	return k.Import(owner, name, pem.EncodeToMemory(block))
}

func (k Keyring) Import(owner int64, name string, private []byte) (models.SSHKey, error) {
	raw, err := ssh.ParseRawPrivateKey(private)
	if err != nil {
		return models.SSHKey{}, ErrLocked
	}
	ed, ok := raw.(*ed25519.PrivateKey)
	if !ok || len(*ed) != ed25519.PrivateKeySize || subtle.ConstantTimeCompare(*ed, ed25519.NewKeyFromSeed(ed.Seed())) != 1 {
		return models.SSHKey{}, ErrLocked
	}
	pub, err := ssh.NewPublicKey(ed.Public())
	if err != nil {
		return models.SSHKey{}, err
	}
	key := models.SSHKey{UserID: owner, Name: name, PublicKey: strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))), Fingerprint: ssh.FingerprintSHA256(pub)}
	key.KeyVersion, key.PrivateKeyCiphertext, err = k.Seal(private, keyLabel(key))
	return key, err
}

func keyLabel(key models.SSHKey) string {
	return fmt.Sprintf("ssh/v1/%d/%s/%s", key.UserID, key.Fingerprint, key.PublicKey)
}

func (k Keyring) Download(key models.SSHKey) ([]byte, error) {
	return k.Open(key.KeyVersion, key.PrivateKeyCiphertext, keyLabel(key))
}
