package feature_test

import (
	"crypto/rsa"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/model"
	"golang.org/x/crypto/ssh"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestKeyFormats(t *testing.T) {
	for name, kind := range map[string]string{"ed25519": ssh.KeyAlgoED25519, "ecdsa-p384": ssh.KeyAlgoECDSA384, "rsa4096": ssh.KeyAlgoRSA} {
		t.Run(name, func(t *testing.T) {
			c := vaultClient(t, secret())
			u := c.Create(factories.User)
			c = c.ActingAs(&u)
			ctx := c.Context()
			comment := "work laptop <alice@example.org>"
			c.PostJSON("/keys", map[string]string{"name": "office", "algorithm": name, "comment": comment}).AssertOK()
			key, err := models.KeysFor(u.ID).First(ctx)
			must(t, err)
			pub, label, _, rest, err := ssh.ParseAuthorizedKey([]byte(key.PublicKey))
			must(t, err)
			if label != comment || pub.Type() != kind || len(rest) != 0 || key.Algorithm() != name {
				t.Fatal("invalid public key or comment")
			}
			if name == "rsa4096" && pub.(ssh.CryptoPublicKey).CryptoPublicKey().(*rsa.PublicKey).N.BitLen() != 4096 {
				t.Fatal("unexpected RSA size")
			}
			path := fmt.Sprintf("/keys/%d/download", key.ID)
			passphrase := "  " + secret() + "  "
			response := c.PostJSON(path, map[string]any{"password": "password", "protect": true, "passphrase": passphrase, "passphrase_confirmation": passphrase}).AssertOK().AssertHeader("Cache-Control", "no-store")
			data := []byte(response.Body)
			if _, err := ssh.ParsePrivateKey(data); err == nil {
				t.Fatal("protected file opened without passphrase")
			}
			if _, err := ssh.ParsePrivateKeyWithPassphrase(data, []byte("wrong")); err == nil {
				t.Fatal("wrong passphrase accepted")
			}
			signer, err := ssh.ParsePrivateKeyWithPassphrase(data, []byte(passphrase))
			must(t, err)
			if ssh.FingerprintSHA256(signer.PublicKey()) != key.Fingerprint {
				t.Fatal("encrypted export changed key pair")
			}
			plain := c.PostJSON(path, map[string]any{"password": "password", "protect": false}).AssertOK()
			signer, err = ssh.ParsePrivateKey([]byte(plain.Body))
			must(t, err)
			if ssh.FingerprintSHA256(signer.PublicKey()) != key.Fingerprint {
				t.Fatal("plain export changed key pair")
			}
			must(t, jobs.StartBackup(ctx, u.ID))
			b, err := model.Query[models.Backup]().First(ctx)
			must(t, err)
			must(t, model.Delete(ctx, &key))
			plan, err := actions.Preview(ctx, b.ObjectKey, u)
			must(t, err)
			must(t, plan.Apply(ctx))
			c.AssertDatabaseHas("ssh_keys", map[string]any{"user_id": u.ID, "public_key": key.PublicKey, "fingerprint": key.Fingerprint})
		})
	}
}

func TestKeyOptionValidation(t *testing.T) {
	c := vaultClient(t, secret())
	u := c.Create(factories.User)
	c = c.ActingAs(&u)
	c.PostJSON("/keys", map[string]string{"name": "test", "algorithm": "aes"}).AssertInvalid("algorithm")
	for _, v := range []string{"device\nssh-ed25519 injected", "a\x00b", strings.Repeat("x", 256)} {
		c.PostJSON("/keys", map[string]string{"name": "test", "comment": v}).AssertInvalid("comment")
	}
	c.AssertDatabaseEmpty("ssh_keys")
	c.PostJSON("/keys", map[string]string{"name": "test"}).AssertOK()
	key, err := models.KeysFor(u.ID).First(c.Context())
	must(t, err)
	path := fmt.Sprintf("/keys/%d/download", key.ID)
	c.PostJSON(path, map[string]any{"password": "password", "protect": true}).AssertInvalid("passphrase")
	c.PostJSON(path, map[string]any{"password": "password", "passphrase": secret(), "passphrase_confirmation": "other"}).AssertInvalid("passphrase_confirmation")
	c.PostJSON(path, map[string]any{"password": "wrong", "protect": false}).AssertInvalid("password")
}
