package services

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"unicode"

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
	return k.GenerateKey(owner, name, "ed25519", "")
}

func ValidComment(comment string) bool {
	return len([]rune(comment)) <= 255 && strings.IndexFunc(comment, unicode.IsControl) < 0
}

func (k Keyring) GenerateKey(owner int64, name, algorithm, comment string) (models.SSHKey, error) {
	if !k.Ready() || !ValidComment(comment) {
		return models.SSHKey{}, ErrLocked
	}
	var private crypto.Signer
	var err error
	switch algorithm {
	case "", "ed25519":
		_, private, err = ed25519.GenerateKey(rand.Reader)
	case "ecdsa-p384":
		private, err = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	case "rsa4096":
		private, err = rsa.GenerateKey(rand.Reader, 4096)
	default:
		return models.SSHKey{}, errors.New("unsupported SSH algorithm")
	}
	if err != nil {
		return models.SSHKey{}, err
	}
	block, err := ssh.MarshalPrivateKey(private, comment)
	if err != nil {
		return models.SSHKey{}, err
	}
	return k.Import(owner, name, pem.EncodeToMemory(block), comment)
}

func (k Keyring) Import(owner int64, name string, private []byte, comment string) (models.SSHKey, error) {
	raw, err := ssh.ParseRawPrivateKey(private)
	if err != nil || !ValidComment(comment) {
		return models.SSHKey{}, ErrLocked
	}
	switch key := raw.(type) {
	case *ed25519.PrivateKey:
		if len(*key) != ed25519.PrivateKeySize || subtle.ConstantTimeCompare(*key, ed25519.NewKeyFromSeed(key.Seed())) != 1 {
			return models.SSHKey{}, ErrLocked
		}
	case *rsa.PrivateKey:
		if key.N.BitLen() != 4096 || key.Validate() != nil {
			return models.SSHKey{}, ErrLocked
		}
	case *ecdsa.PrivateKey:
		if key.Curve != elliptic.P384() {
			return models.SSHKey{}, ErrLocked
		}
	default:
		return models.SSHKey{}, ErrLocked
	}
	pub, err := ssh.NewPublicKey(raw.(crypto.Signer).Public())
	if err != nil {
		return models.SSHKey{}, err
	}
	key := models.SSHKey{
		UserID: owner, Name: name,
		PublicKey:   strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))),
		Fingerprint: ssh.FingerprintSHA256(pub),
	}
	if comment != "" {
		key.PublicKey += " " + comment
	}
	key.KeyVersion, key.PrivateKeyCiphertext, err = k.Seal(private, keyLabel(key))
	return key, err
}

func (k Keyring) Export(key models.SSHKey, passphrase string) ([]byte, error) {
	data, err := k.Download(key)
	if err != nil || passphrase == "" {
		return data, err
	}
	private, err := ssh.ParseRawPrivateKey(data)
	if err != nil {
		return nil, ErrLocked
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(private, models.KeyComment(key.PublicKey), []byte(passphrase))
	if err != nil {
		return nil, ErrLocked
	}
	return pem.EncodeToMemory(block), nil
}

func keyLabel(key models.SSHKey) string {
	return fmt.Sprintf("ssh/v1/%d/%s/%s", key.UserID, key.Fingerprint, key.PublicKey)
}

func (k Keyring) Download(key models.SSHKey) ([]byte, error) {
	return k.Open(key.KeyVersion, key.PrivateKeyCiphertext, keyLabel(key))
}
