# Keyfolio

Keyfolio is a self-hosted SSH key manager. Generate a key pair in your browser, copy the public key to a server, and download the private key in OpenSSH format. Keyfolio stores keys in SQLite and can back them up to a private Cloudflare R2 bucket.

[Quick start](#quick-start) · [Using Keyfolio](#using-keyfolio) · [Backups](#cloudflare-r2-backups) · [Recovery](#restore-a-vault) · [Development](#local-development)

**Who can access the keys?** Keyfolio generates and decrypts private keys on the application server. Anyone who controls the server and its encryption keys can access the vault. Run it on a host you trust. A download passphrase protects that exported file only.

## Quick start

You need Docker with Compose v2 or later, OpenSSL, and a POSIX shell. Run the commands from the repository root. You can use Keyfolio without an R2 account.

### 1. Create a local configuration

For a **new installation**, run this block once. It creates a private `.env` from [the example configuration](.env.example), generates three independent secrets, and refuses to overwrite an existing file.

```sh
(
  set -euC
  umask 077
  app_key=$(openssl rand -base64 32)
  vault_key=$(openssl rand -base64 32)
  recovery_key=$(openssl rand -base64 32)
  {
    grep -Ev '^(APP_KEY|VAULT_KEYS|RECOVERY_KEYS)=' .env.example
    printf '\nAPP_KEY=base64:%s\nVAULT_KEYS=%s\nRECOVERY_KEYS=%s\n' \
      "$app_key" "$vault_key" "$recovery_key"
  } > .env
)
```

**Save the secrets in a password manager outside the host and the backup bucket.** If you already have data, keep the original keys. Generating replacements will not unlock existing data.

### 2. Start the services

```sh
docker compose up -d --build --wait
docker compose ps -a
```

The `migrate` service applies pending migrations and exits with code 0. The web app, queue worker, and scheduler then start. If startup fails, check `docker compose logs migrate app`.

### 3. Create your first account

```sh
docker compose exec -u keyfolio app keyfolio vault:user
```

Enter your email and a password of 12–72 bytes when prompted. Open [http://localhost:8080](http://localhost:8080) and sign in. There are no default credentials or public registration. Run the command again to add another account.

> [!NOTE]
> **Using Dockhand?** Open a terminal in the `app` container as `keyfolio` (UID 1000), then run `keyfolio vault:user`. Check the current user with `whoami`. If the terminal opens as `root` and you cannot change users, run the Docker Compose command above from the host in the project directory.
>
> Compose drops all Linux capabilities. A root shell can therefore get `unable to open database file (14)` when accessing `/app/storage`, which is owned by `keyfolio` with permissions `0700`. Keep those permissions and run admin commands as `keyfolio`.

## Using Keyfolio

1. Select **New key** and enter a name. Ed25519 is the default. ECDSA P-384 and RSA 4096 are also available.
2. Optionally add a **Public comment**, such as `laptop` or `alice@example.org`. Anyone who sees the public key can read this label. It does not affect the fingerprint.
3. Copy the public key to your server or Git hosting provider. Use the SHA-256 fingerprint to confirm which key you installed.
4. Select **Download private key** and confirm your account password. File protection is enabled by default. Choose a separate passphrase or turn protection off for this download. Keyfolio does not store the file passphrase.

On Linux or macOS, restrict access to the downloaded file before using it. For example, after moving it to `~/.ssh/work`:

```sh
chmod 600 ~/.ssh/work
ssh -i ~/.ssh/work user@your-server
```

Renaming a key preserves the pair. **Deleting a key does not revoke server access.** Remove its public key from each server or service separately. Older backups may still contain the deleted key.

Use **Edit profile** to change your display name, login email, or password. Record the **Backup identity** shown there. It stays tied to the original email so older archives remain recoverable after a login change.

## Storage and deployment

Compose publishes the app on `127.0.0.1:8080` and stores SQLite in the named `storage` volume at `/app/storage/database.sqlite`. The native development database is separate and is never copied into the image.

- Stop the stack with `docker compose down`. **Adding `-v` deletes the volume and its database.**
- Change `KEYFOLIO_PORT` to use another local port. For remote access, use an HTTPS reverse proxy and set `KEYFOLIO_URL` to the public origin, such as `https://keys.example.org`.
- After changing configuration or updating the source, run `docker compose up -d --build --wait` again. Back up your data before upgrading.

### Encryption keys

| Setting | Purpose |
| --- | --- |
| `APP_KEY` | Application encryption, including protected cookies. |
| `VAULT_KEYS` | Encrypts private keys in SQLite using AES-256-GCM. |
| `RECOVERY_KEYS` | Encrypts complete per-account archives before upload to R2. |

Keep the two key lists separate. For rotation, prepend a fresh Base64-encoded 32-byte key to the relevant comma-separated list. The first key encrypts new data. Retain older keys until all data that depends on them has been replaced or retired. Rotation does not automatically re-encrypt existing records or archives.

## Cloudflare R2 backups

Create a dedicated private bucket with public access disabled. Create [R2 S3 credentials](https://developers.cloudflare.com/r2/api/tokens/) with **Object Read & Write** access limited to that bucket. Edit the existing entries in `.env` so each setting appears only once.

```dotenv
AWS_ENDPOINT=https://<account-id>.r2.cloudflarestorage.com
AWS_BUCKET=<bucket-name>
AWS_ACCESS_KEY_ID=<access-key-id>
AWS_SECRET_ACCESS_KEY=<secret-access-key>
AWS_DEFAULT_REGION=auto
AWS_USE_PATH_STYLE_ENDPOINT=true
```

Use the S3 API endpoint without the bucket name. Recreate the services with `docker compose up -d --wait`, select **Back up now**, and wait for **Verified backup**. The worker reads the uploaded object back and verifies it before reporting success.

The scheduler runs daily at **02:00 UTC** by default. Each job has up to three attempts. Daily cleanup removes recorded successful backups older than 30 days while keeping the latest successful backup for each account. If the database is lost, review older objects manually because the local retention history is lost too.

## Restore a vault

An archive contains one account’s SSH key pairs and metadata. It does not contain login credentials, sessions, or a copy of the SQLite database.

1. Configure access to the same bucket and supply the original `RECOVERY_KEYS`. The destination can use a new `VAULT_KEYS` value. Start the services to apply migrations.
2. Verify the owner’s identity. If the account is missing, run `docker compose exec -u keyfolio app keyfolio vault:user` using the **Backup identity** recorded before the loss.
3. Run the restore command:

   ```sh
   docker compose exec app keyfolio vault:restore
   ```

4. Enter the account’s current login email. Choose the archive path without quotes, review its timestamp and key counts, then confirm.
5. Compare the restored fingerprints with your records. Check for keys revoked since the backup.

The restore skips identical fingerprints. A name conflict stops the restore without overwriting local keys. Rename the conflicting local key and retry.

## Local development

Keyfolio uses Laravel for Go, Inertia, React, TypeScript, Tailwind CSS, and SQLite. Install Go 1.27 and a Node.js version supported by [package.json](package.json), such as Node.js 24.11 or later in the 24.x series.

Create `.env` using [step 1](#1-create-a-local-configuration) if needed. Then run:

```sh
npm ci
npm run build
go run . migrate
go run . vault:user
go run . serve
```

Open [http://localhost:8000](http://localhost:8000). Skip account creation if you already have a local account. For hot reload, use `npm run dev` in place of `go run . serve`. It also starts the queue worker.

When running natively with backups enabled, run `go run . queue:work` and `go run . schedule:work` in separate terminals. Skip the extra worker when using `npm run dev`. Use `go run . vault:restore` for native recovery.

### Tests and checks

```sh
go test ./...
go vet ./...
npm run types:check
npm run check
npm run build
```

The default tests use isolated SQLite databases, fake storage, and a local S3 test server. They do not require Cloudflare credentials.

To test live recovery, export `TEST_AWS_ENDPOINT`, `TEST_AWS_BUCKET`, `TEST_AWS_ACCESS_KEY_ID`, and `TEST_AWS_SECRET_ACCESS_KEY` for a **dedicated private test bucket**. The test uploads a disposable encrypted archive, restores it into a fresh database, checks the fingerprint and duplicate handling, and attempts to remove the test object.

```sh
RUN_R2_RECOVERY_TEST=1 go test ./tests/feature -run '^TestLiveR2Recovery$' -count=1 -v
```

## Contributing

Include tests for changed behavior and run the checks above before opening a pull request. Use disposable keys and redact sensitive data from examples, screenshots, and logs. Never publish private keys, database files, or real credentials in an issue or commit.

## License

[MIT](LICENSE.md)
