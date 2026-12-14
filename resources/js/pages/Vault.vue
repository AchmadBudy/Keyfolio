<script setup lang="ts">
import { Form, Head, Link, router } from '@inertiajs/vue3';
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
} from '@lucide/vue';
import { computed, ref, watch } from 'vue';
import KeyDialog from '../KeyDialog.vue';
import type { Key, Mode } from '../vault';
import Brand from '../Brand.vue';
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

const props = defineProps<Props>();
const mode = ref<Mode>();
const query = ref('');
const copied = ref('');
const history = ref(false);
const items = computed(() => props.keys ?? []);
const item = computed(() => items.value.find((k) => k.id === props.selected) ?? items.value[0]);
const filtered = computed(() =>
    items.value.filter(
        (k) => k.name.toLowerCase().includes(query.value.toLowerCase()) || k.fingerprint.includes(query.value),
    ),
);
const latest = computed(() => props.backups?.[0]);
const pending = computed(() => props.backups?.some((b) => b.status === 'pending'));
watch(
    pending,
    (active, _, onCleanup) => {
        if (import.meta.env.SSR || !active) return;
        const timer = setInterval(() => router.reload({ only: ['backups'] }), 4000);
        onCleanup(() => clearInterval(timer));
    },
    { immediate: true },
);
function closeDialog() {
    mode.value = undefined;
    query.value = '';
}
async function copy(key: Key) {
    try {
        await navigator.clipboard.writeText(key.publicKey);
        copied.value = 'Copied';
    } catch {
        copied.value = 'Select and copy manually';
    }
    setTimeout(() => (copied.value = ''), 2500);
}
</script>

<template>
    <Head title="SSH keys · Keyfolio" />
    <header>
        <div class="shell row">
            <Brand />
            <div class="account">
                <span>{{ email }}</span>
                <Link class="profile-link" href="/profile">
                    <UserRound />
                    Edit profile
                </Link>
                <Link href="/logout" method="post" as="button" title="Sign out" aria-label="Sign out">
                    <LogOut />
                </Link>
            </div>
        </div>
    </header>
    <main class="shell workspace">
        <div class="row heading">
            <div>
                <p class="eyebrow">PERSONAL VAULT</p>
                <h1>SSH keys <span>{{ items.length }}</span></h1>
            </div>
            <button class="primary" :disabled="!ready" @click="mode = 'new'"><Plus /> New key</button>
        </div>
        <p v-if="!ready" role="alert">Vault locked. Configure VAULT_KEYS to generate and download keys.</p>
        <section class="panel">
            <aside>
                <div class="search">
                    <Search />
                    <input type="search" aria-label="Search keys" placeholder="Name or fingerprint" v-model="query" />
                </div>
                <Link
                    v-for="k in filtered"
                    :key="k.id"
                    :href="'/keys/' + k.id"
                    :class="k.id === item?.id ? 'entry active' : 'entry'"
                    preserveState
                    @click="copied = ''"
                >
                    <KeyRound />
                    <div>
                        <strong>{{ k.name }}</strong>
                        <code :title="k.fingerprint">{{ k.fingerprint }}</code>
                        <small>{{ date(k.createdAt) }}</small>
                    </div>
                    <ChevronRight />
                </Link>
                <p v-if="!filtered.length" class="empty">{{ items.length ? 'No matching keys' : 'No keys yet' }}</p>
            </aside>
            <article v-if="item">
                <div class="row">
                    <span class="tag">{{ algorithm(item) }}</span>
                    <div class="actions">
                        <button @click="mode = 'rename'">
                            <Pencil />
                            Rename
                        </button>
                        <button class="icon remove" aria-label="Delete key" @click="mode = 'delete'">
                            <Trash2 />
                        </button>
                    </div>
                </div>
                <h2>{{ item.name }}</h2>
                <p>Created {{ date(item.createdAt) }}</p>
                <h3>Fingerprint</h3>
                <code>{{ item.fingerprint }}</code>
                <div class="row public">
                    <h3>Public key</h3>
                    <button class="copy" @click="copy(item)">
                        <Check v-if="copied === 'Copied'" /><Copy v-else />
                        {{ copied || 'Copy' }}
                    </button>
                </div>
                <pre>{{ item.publicKey }}</pre>
                <button :disabled="!ready" @click="mode = 'download'">
                    <Download />
                    Download private key
                </button>
            </article>
            <article v-else class="intro">
                <span>
                    <KeyRound />
                </span>
                <h2>Create your first key</h2>
                <p>Give it a name to generate a new SSH key pair.</p>
                <button :disabled="!ready" @click="mode = 'new'"><Plus /> Generate key</button>
            </article>
        </section>
        <section class="backup">
            <div class="row">
                <div class="summary">
                    <Cloud />
                    <div>
                        <h3>Cloudflare R2</h3>
                        <p>
                            {{
                                !connected
                                    ? 'Not configured · Add R2 credentials and a recovery key to enable backups.'
                                    : latest
                                      ? latest.status === 'failed'
                                          ? 'Backup failed. Check your R2 settings and retry.'
                                          : latest.status === 'pending'
                                            ? 'Backup in progress…'
                                            : 'Verified backup · ' + date(latest.completedAt ?? latest.createdAt)
                                      : 'No backups yet · Encrypted archives'
                            }}
                        </p>
                    </div>
                </div>
                <Form v-slot="{ errors, processing }" action="/backups" method="post">
                    <button :disabled="!ready || !connected || processing || pending">
                        <CloudUpload />
                        Back up now
                    </button>
                    <p v-if="errors.backup" role="alert">{{ errors.backup }}</p>
                </Form>
            </div>
            <template v-if="backups?.length">
                <button class="copy" @click="history = !history">{{ history ? 'Hide' : 'Show' }} recent backups</button>
                <template v-if="history">
                    <p v-for="b in backups" :key="b.id">
                        {{ new Date(b.createdAt).toLocaleString() }} · {{ b.status }}
                    </p>
                </template></template
            >
        </section>
    </main>
    <KeyDialog v-if="mode" :email="email" :mode="mode" :item="item" @close="closeDialog" />
</template>
