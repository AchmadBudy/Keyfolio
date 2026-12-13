import { Form, Head, Link, router } from '@inertiajs/react';
import {
    Check,
    ChevronRight,
    Cloud,
    CloudUpload,
    Copy,
    Download,
    KeyRound,
    LogOut,
    Pencil,
    Plus,
    Search,
    Trash2,
    UserRound,
    X,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import Brand from '../Brand';

interface Key {
    id: number;
    name: string;
    fingerprint: string;
    publicKey: string;
    createdAt: string;
}
interface Backup {
    id: number;
    status: string;
    createdAt: string;
    completedAt: string | null;
}
interface Props {
    email: string;
    keys: Key[] | null;
    selected: number;
    backups: Backup[] | null;
    connected: boolean;
    ready: boolean;
}
type Mode = 'new' | 'rename' | 'delete' | 'download';
const titles = { new: 'New SSH key', rename: 'Rename key', delete: 'Delete key', download: 'Download private key' };
function algorithm(key: Key) {
    if (key.publicKey.startsWith('ssh-rsa ')) return 'RSA 4096';
    if (key.publicKey.startsWith('ecdsa-sha2-nistp384 ')) return 'ECDSA P-384';
    return 'Ed25519';
}

function date(value: string) {
    return new Date(value).toLocaleDateString('en-GB', {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        timeZone: 'UTC',
    });
}

function KeyDialog({ mode, item, close, email }: { mode: Mode; item?: Key; close: () => void; email: string }) {
    const ref = useRef<HTMLDialogElement>(null);
    const [protect, setProtect] = useState(true);
    const accountPassword = useRef<HTMLInputElement>(null);
    const phrase = useRef<HTMLInputElement>(null);
    const confirmation = useRef<HTMLInputElement>(null);
    const comment = useRef<HTMLInputElement>(null);
    const [message, setMessage] = useState('');
    const [busy, setBusy] = useState(false);
    useEffect(() => {
        ref.current?.showModal();
    }, []);
    const path = '/keys/' + String(item?.id);
    async function download() {
        const field = accountPassword.current;
        if (protect) {
            if (!phrase.current?.reportValidity() || !confirmation.current?.reportValidity()) return;
            if (!phrase.current.value.trim() || new TextEncoder().encode(phrase.current.value).length > 1024) {
                setMessage('Use a non-empty passphrase up to 1024 bytes.');
                return;
            }
            if (phrase.current.value !== confirmation.current.value) {
                setMessage('Passphrases must match.');
                return;
            }
        }
        const passphrase = protect ? phrase.current?.value : '';
        if (!field?.reportValidity()) return;
        setBusy(true);
        const password = field.value;
        field.value = '';
        try {
            const token =
                document.cookie
                    .split('; ')
                    .find((c) => c.startsWith('XSRF-TOKEN='))
                    ?.slice('XSRF-TOKEN='.length) ?? '';
            const res = await fetch(path + '/download', {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': decodeURIComponent(token),
                },
                body: JSON.stringify({
                    password,
                    protect,
                    passphrase,
                    passphrase_confirmation: protect ? confirmation.current?.value : '',
                }),
                cache: 'no-store',
            });
            if (!res.ok || !res.headers.get('content-disposition')?.startsWith('attachment')) {
                setMessage(
                    res.status === 422
                        ? 'Check your account password and file passphrase.'
                        : res.status === 429
                          ? 'Too many attempts. Try again in a minute.'
                          : 'Download unavailable. Check your session and retry.',
                );
                return;
            }
            const link = document.createElement('a');
            link.href = URL.createObjectURL(await res.blob());
            link.download = res.headers.get('content-disposition')?.match(/filename=(id_[a-z0-9_-]+)/)?.[1] ?? 'id_ssh';
            link.click();
            setTimeout(() => URL.revokeObjectURL(link.href), 1000);
            close();
        } catch {
            setMessage('Connection failed. Try again.');
        } finally {
            setBusy(false);
        }
    }
    return (
        <dialog ref={ref} onCancel={close} aria-label={titles[mode]}>
            <div className="row">
                <h2>{titles[mode]}</h2>
                <button className="icon" aria-label="Close" onClick={close}>
                    <X />
                </button>
            </div>
            {mode === 'download' ? (
                <>
                    <p>
                        Download <b>{item?.name}</b> in OpenSSH format. Keep the file private and set permissions to{' '}
                        <code>chmod 600</code>.
                    </p>
                    <label>
                        Account password
                        <input
                            type="password"
                            required
                            autoComplete="current-password"
                            ref={accountPassword}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter' && !busy) void download();
                            }}
                        />
                    </label>
                    <label className="switch-row">
                        <input
                            type="checkbox"
                            checked={protect}
                            disabled={busy}
                            onChange={(e) => {
                                setProtect(e.target.checked);
                                setMessage('');
                            }}
                        />
                        Protect file with a passphrase
                    </label>
                    {protect ? (
                        <>
                            <small>Use a separate phrase for this file. Keyfolio won’t save it.</small>
                            <label>
                                File passphrase
                                <input ref={phrase} type="password" autoComplete="new-password" required />
                            </label>
                            <label>
                                Confirm passphrase
                                <input
                                    ref={confirmation}
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter' && !busy) void download();
                                    }}
                                />
                            </label>
                        </>
                    ) : (
                        <p className="warning">Anyone with a copy of this file can use it without a passphrase.</p>
                    )}
                    {message && <p role="alert">{message}</p>}
                    <button className="primary" disabled={busy} onClick={() => void download()}>
                        Download file <Download />
                    </button>
                </>
            ) : (
                <Form
                    action={mode === 'new' ? '/keys' : path}
                    method={mode === 'new' ? 'post' : mode === 'rename' ? 'patch' : 'delete'}
                    onSuccess={close}
                >
                    {({ errors, processing }) => (
                        <>
                            {mode === 'delete' ? (
                                <p>
                                    Type <b>{item?.name}</b> to confirm. Older backups may retain this key. Remove the
                                    public key from your servers separately to revoke access.
                                </p>
                            ) : (
                                <p>
                                    {mode === 'new'
                                        ? 'Only a name is required. Choose file protection when you download the private key.'
                                        : 'The key pair and fingerprint will stay the same.'}
                                </p>
                            )}
                            <label>
                                Key name
                                <input
                                    name="name"
                                    required
                                    maxLength={100}
                                    defaultValue={mode === 'rename' ? item?.name : ''}
                                    placeholder={mode === 'new' ? 'e.g. work-laptop' : ''}
                                />
                            </label>
                            {mode === 'new' && (
                                <>
                                    <label>
                                        Key type
                                        <select name="algorithm" defaultValue="ed25519">
                                            <option value="ed25519">Ed25519 (recommended)</option>
                                            <option value="ecdsa-p384">ECDSA P-384</option>
                                            <option value="rsa4096">RSA 4096</option>
                                        </select>
                                    </label>
                                    {errors.algorithm && <p role="alert">{errors.algorithm}</p>}
                                    <label>
                                        Public comment <small>Optional</small>
                                        <input
                                            ref={comment}
                                            name="comment"
                                            maxLength={255}
                                            placeholder="Email or device label"
                                        />
                                    </label>
                                    <div className="comment-help">
                                        <small>Visible at the end of your public key.</small>
                                        <button
                                            type="button"
                                            className="copy"
                                            onClick={() => {
                                                if (comment.current) {
                                                    comment.current.value = email;
                                                    comment.current.focus();
                                                }
                                            }}
                                        >
                                            Use my email
                                        </button>
                                    </div>
                                    {errors.comment && <p role="alert">{errors.comment}</p>}
                                </>
                            )}
                            {errors.name && <p role="alert">{errors.name}</p>}
                            <button className={mode === 'delete' ? 'danger' : 'primary'} disabled={processing}>
                                {mode === 'new' ? 'Generate key' : titles[mode]}
                            </button>
                        </>
                    )}
                </Form>
            )}
        </dialog>
    );
}

export default function Vault({ email, keys, selected, backups, connected, ready }: Props) {
    const [mode, setMode] = useState<Mode>();
    const [query, setQuery] = useState('');
    const [copied, setCopied] = useState('');
    const [history, setHistory] = useState(false);
    const items = keys ?? [];
    const item = items.find((k) => k.id === selected) ?? items[0];
    const filtered = items.filter(
        (k) => k.name.toLowerCase().includes(query.toLowerCase()) || k.fingerprint.includes(query),
    );
    const latest = backups?.[0];
    const pending = backups?.some((b) => b.status === 'pending');
    useEffect(() => {
        if (!pending) return;
        const timer = setInterval(() => router.reload({ only: ['backups'] }), 4000);
        return () => clearInterval(timer);
    }, [pending]);
    async function copy(key: Key) {
        try {
            await navigator.clipboard.writeText(key.publicKey);
            setCopied('Copied');
        } catch {
            setCopied('Select and copy manually');
        }
        setTimeout(() => setCopied(''), 2500);
    }
    return (
        <>
            <Head title="SSH keys · Keyfolio" />
            <header>
                <div className="shell row">
                    <Brand />
                    <div className="account">
                        <span>{email}</span>
                        <Link className="profile-link" href="/profile">
                            <UserRound />
                            Edit profile
                        </Link>
                        <Link href="/logout" method="post" as="button" title="Sign out" aria-label="Sign out">
                            <LogOut />
                        </Link>
                    </div>
                </div>
            </header>
            <main className="shell workspace">
                <div className="row heading">
                    <div>
                        <p className="eyebrow">PERSONAL VAULT</p>
                        <h1>
                            SSH keys <span>{items.length}</span>
                        </h1>
                    </div>
                    <button className="primary" disabled={!ready} onClick={() => setMode('new')}>
                        <Plus /> New key
                    </button>
                </div>
                {!ready && <p role="alert">Vault locked. Configure VAULT_KEYS to generate and download keys.</p>}
                <section className="panel">
                    <aside>
                        <div className="search">
                            <Search />
                            <input
                                type="search"
                                aria-label="Search keys"
                                placeholder="Name or fingerprint"
                                value={query}
                                onChange={(e) => setQuery(e.target.value)}
                            />
                        </div>
                        {filtered.map((k) => (
                            <Link
                                key={k.id}
                                href={'/keys/' + k.id}
                                className={k.id === item?.id ? 'entry active' : 'entry'}
                                preserveState
                                onClick={() => setCopied('')}
                            >
                                <KeyRound />
                                <div>
                                    <strong>{k.name}</strong>
                                    <code title={k.fingerprint}>{k.fingerprint}</code>
                                    <small>{date(k.createdAt)}</small>
                                </div>
                                <ChevronRight />
                            </Link>
                        ))}
                        {!filtered.length && (
                            <p className="empty">{items.length ? 'No matching keys' : 'No keys yet'}</p>
                        )}
                    </aside>
                    {item ? (
                        <article>
                            <div className="row">
                                <span className="tag">{algorithm(item)}</span>
                                <div className="actions">
                                    <button onClick={() => setMode('rename')}>
                                        <Pencil />
                                        Rename
                                    </button>
                                    <button
                                        className="icon remove"
                                        aria-label="Delete key"
                                        onClick={() => setMode('delete')}
                                    >
                                        <Trash2 />
                                    </button>
                                </div>
                            </div>
                            <h2>{item.name}</h2>
                            <p>Created {date(item.createdAt)}</p>
                            <h3>Fingerprint</h3>
                            <code>{item.fingerprint}</code>
                            <div className="row public">
                                <h3>Public key</h3>
                                <button className="copy" onClick={() => void copy(item)}>
                                    {copied === 'Copied' ? <Check /> : <Copy />}
                                    {copied || 'Copy'}
                                </button>
                            </div>
                            <pre>{item.publicKey}</pre>
                            <button disabled={!ready} onClick={() => setMode('download')}>
                                <Download />
                                Download private key
                            </button>
                        </article>
                    ) : (
                        <article className="intro">
                            <span>
                                <KeyRound />
                            </span>
                            <h2>Create your first key</h2>
                            <p>Give it a name to generate a new SSH key pair.</p>
                            <button disabled={!ready} onClick={() => setMode('new')}>
                                <Plus /> Generate key
                            </button>
                        </article>
                    )}
                </section>
                <section className="backup">
                    <div className="row">
                        <div className="summary">
                            <Cloud />
                            <div>
                                <h3>Cloudflare R2</h3>
                                <p>
                                    {!connected
                                        ? 'Not configured · Add R2 credentials and a recovery key to enable backups.'
                                        : latest
                                          ? latest.status === 'failed'
                                              ? 'Backup failed. Check your R2 settings and retry.'
                                              : latest.status === 'pending'
                                                ? 'Backup in progress…'
                                                : 'Verified backup · ' + date(latest.completedAt ?? latest.createdAt)
                                          : 'No backups yet · Encrypted archives'}
                                </p>
                            </div>
                        </div>
                        <Form action="/backups" method="post">
                            {({ processing, errors }) => (
                                <>
                                    <button disabled={!ready || !connected || processing || pending}>
                                        <CloudUpload />
                                        Back up now
                                    </button>
                                    {errors.backup && <p role="alert">{errors.backup}</p>}
                                </>
                            )}
                        </Form>
                    </div>
                    {!!backups?.length && (
                        <>
                            <button className="copy" onClick={() => setHistory(!history)}>
                                {history ? 'Hide' : 'Show'} recent backups
                            </button>
                            {history &&
                                backups.map((b) => (
                                    <p key={b.id}>
                                        {new Date(b.createdAt).toLocaleString()} · {b.status}
                                    </p>
                                ))}
                        </>
                    )}
                </section>
            </main>
            {mode && (
                <KeyDialog
                    email={email}
                    mode={mode}
                    item={item}
                    close={() => {
                        setMode(undefined);
                        setQuery('');
                    }}
                />
            )}
        </>
    );
}
