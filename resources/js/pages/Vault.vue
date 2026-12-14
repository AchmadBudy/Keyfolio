<script setup lang="ts">
import { Form, Head, Link, router } from '@inertiajs/vue3';
import {
    Check,
    ChevronRight,
    Cloud,
    CloudUpload,
    Copy,
    Download,
    Fingerprint,
    History,
    KeyRound,
    LockKeyhole,
    Pencil,
    Plus,
    Search,
    Terminal,
    Trash2,
} from '@lucide/vue';
import { computed, ref, watch } from 'vue';
import KeyDialog from '../components/KeyDialog.vue';
import Layout from '../components/Layout.vue';
import type { Key, Mode } from '../vault';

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
function statusPill(status: string) {
    if (status === 'pending') return 'kf-pill kf-pill-warn';
    if (status === 'failed') return 'kf-pill kf-pill-bad';
    return 'kf-pill kf-pill-ok';
}

const props = defineProps<Props>();
const mode = ref<Mode>();
const query = ref('');
const copied = ref('');
const history = ref(false);
const items = computed(() => props.keys ?? []);
const detail = ref<HTMLElement>();
function showDetail() {
    if (window.matchMedia('(max-width: 1024px)').matches) {
        detail.value?.focus({ preventScroll: true });
        detail.value?.scrollIntoView({ block: 'start' });
    }
}

const item = computed(() => items.value.find((k) => k.id === props.selected) ?? items.value[0]);
const filtered = computed(() =>
    items.value.filter(
        (k) => k.name.toLowerCase().includes(query.value.toLowerCase()) || k.fingerprint.includes(query.value),
    ),
);
const algoCounts = computed(() => {
    const counts = { Ed25519: 0, 'ECDSA P-384': 0, 'RSA 4096': 0 };
    for (const k of items.value) counts[algorithm(k)] += 1;
    return counts;
});
const latest = computed(() => props.backups?.[0]);
const pending = computed(() => props.backups?.some((b) => b.status === 'pending'));
const backupText = computed(() => {
    if (!props.connected) return 'Not configured · Add R2 credentials and a recovery key to enable backups.';
    if (!latest.value) return 'No backups yet · Encrypted archives';
    if (latest.value.status === 'failed') return 'Backup failed. Check your R2 settings and retry.';
    if (latest.value.status === 'pending') return 'Backup in progress…';
    return 'Verified backup · ' + date(latest.value.completedAt ?? latest.value.createdAt);
});
const backupPill = computed(() => {
    if (!props.connected) return 'kf-pill kf-pill-idle';
    if (!latest.value) return 'kf-pill kf-pill-idle';
    return statusPill(latest.value.status);
});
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
}
async function copyText(text: string, kind: string) {
    try {
        await navigator.clipboard.writeText(text);
        copied.value = kind === 'public' ? 'Copied' : 'Copied fingerprint';
    } catch {
        copied.value = 'Select and copy manually';
    }
    setTimeout(() => (copied.value = ''), 2500);
}
</script>

<template>
    <Head title="SSH keys · Keyfolio" />
    <Layout :email="email" active="vault">
        <div class="kf-pagehead">
            <div>
                <p class="kf-eyebrow">Personal vault</p>
                <div class="kf-titlerow">
                    <h1 class="kf-h1">SSH keys</h1>
                    <span class="kf-countpill">{{ items.length }}</span>
                </div>
                <p class="kf-sub">
                    Generate a key pair, copy the public key to your server, and download the private key only when you
                    need it.
                </p>
            </div>
            <button class="kf-btn kf-btn-primary kf-btn-lg" :disabled="!ready" @click="mode = 'new'">
                <Plus class="kf-ic-lg" />
                New key
            </button>
        </div>

        <p v-if="!ready" role="alert" class="kf-alert">
            <LockKeyhole class="kf-ic-lg" />
            Vault locked. Configure VAULT_KEYS to generate and download keys.
        </p>

        <div class="kf-stats">
            <div class="kf-card kf-stat">
                <div class="kf-stat-label">
                    Total keys
                    <KeyRound />
                </div>
                <p class="kf-stat-value">{{ items.length }}</p>
                <p class="kf-stat-note">Across all algorithms</p>
            </div>
            <div class="kf-card kf-stat">
                <div class="kf-stat-label">
                    Algorithms
                    <Fingerprint />
                </div>
                <div style="margin-top: 10px">
                    <div class="kf-algorow"><span>Ed25519</span><b>{{ algoCounts.Ed25519 }}</b></div>
                    <div class="kf-algorow"><span>ECDSA P-384</span><b>{{ algoCounts['ECDSA P-384'] }}</b></div>
                    <div class="kf-algorow"><span>RSA 4096</span><b>{{ algoCounts['RSA 4096'] }}</b></div>
                </div>
            </div>
            <div class="kf-card kf-stat">
                <div class="kf-stat-label">
                    R2 backup
                    <Cloud />
                </div>
                <div style="margin-top: 14px">
                    <span :class="backupPill">
                        {{ !connected ? 'Not configured' : latest ? latest.status : 'No backups' }}
                    </span>
                </div>
                <p class="kf-stat-note" style="margin-top: 10px" :title="backupText">{{ backupText }}</p>
            </div>
        </div>

        <div class="kf-vaultgrid">
            <div class="kf-listcol">
                <section class="kf-card kf-listcard">
                    <div class="kf-search">
                        <Search />
                        <input
                            type="search"
                            class="kf-input"
                            aria-label="Search keys"
                            placeholder="Name or fingerprint"
                            v-model="query"
                        />
                    </div>
                    <div class="kf-entries">
                        <Link
                            v-for="k in filtered"
                            :key="k.id"
                            :href="'/keys/' + k.id"
                            preserveState
                            preserve-scroll
                            @success="showDetail"
                            :class="k.id === item?.id ? 'kf-entry is-active' : 'kf-entry'"
                            @click="copied = ''"
                        >
                            <span class="kf-entry-ic">
                                <KeyRound />
                            </span>
                            <span class="kf-entry-main">
                                <strong class="kf-entry-name">{{ k.name }}</strong>
                                <code class="kf-entry-fp" :title="k.fingerprint">{{ k.fingerprint }}</code>
                                <small class="kf-entry-date">{{ date(k.createdAt) }}</small>
                            </span>
                            <span class="kf-pill kf-pill-idle kf-entry-algo">{{ algorithm(k) }}</span>
                            <ChevronRight class="kf-entry-chev kf-ic-sm" />
                        </Link>
                        <p v-if="!filtered.length" class="kf-emptylist">
                            {{
                                items.length
                                    ? 'No matching keys'
                                    : 'No keys yet — create your first key to get started.'
                            }}
                        </p>
                    </div>
                </section>
            </div>

            <article v-if="item" ref="detail" tabindex="-1" class="kf-card kf-detail">
                <div class="kf-detail-top">
                    <span class="kf-pill kf-pill-ok">{{ algorithm(item) }}</span>
                    <span class="kf-created">Created {{ date(item.createdAt) }}</span>
                </div>
                <h2 class="kf-keyname">{{ item.name }}</h2>

                <div class="kf-sectionhead">
                    <h3 class="kf-sectionlabel">
                        <Fingerprint class="kf-ic-sm" />
                        Fingerprint
                    </h3>
                    <button class="kf-copybtn" @click="copyText(item.fingerprint, 'fingerprint')">
                        <Check v-if="copied === 'Copied fingerprint'" class="kf-ic-sm" />
                        <Copy v-else class="kf-ic-sm" />
                        {{ copied === 'Copied fingerprint' ? 'Copied' : 'Copy' }}
                    </button>
                </div>
                <code class="kf-fp">{{ item.fingerprint }}</code>

                <div class="kf-sectionhead">
                    <h3 class="kf-sectionlabel">
                        <Terminal class="kf-ic-sm" />
                        Public key
                    </h3>
                    <button class="kf-copybtn" @click="copyText(item.publicKey, 'public')">
                        <Check v-if="copied === 'Copied'" class="kf-ic-sm" />
                        <Copy v-else class="kf-ic-sm" />
                        {{ copied === 'Copied' || copied === 'Select and copy manually' ? copied : 'Copy public key' }}
                    </button>
                </div>
                <pre class="kf-pre">{{ item.publicKey }}</pre>

                <div class="kf-actions">
                    <button class="kf-btn kf-btn-primary kf-btn-grow" :disabled="!ready" @click="mode = 'download'">
                        <Download class="kf-ic-lg" />
                        Download private key
                    </button>
                    <button class="kf-btn kf-btn-ghost" @click="mode = 'rename'">
                        <Pencil />
                        Rename
                    </button>
                    <button class="kf-btn kf-btn-danger" aria-label="Delete key" @click="mode = 'delete'">
                        <Trash2 />
                        Delete
                    </button>
                </div>
                <p class="kf-hint">
                    <Terminal class="kf-ic-sm" />
                    After downloading, lock the file down:
                    <code class="kf-codechip">chmod 600 ~/.ssh/&lt;key&gt;</code>
                </p>
            </article>

            <article v-else class="kf-empty">
                <span class="kf-empty-ic">
                    <KeyRound />
                </span>
                <h2 class="kf-empty-title">Create your first key</h2>
                <p class="kf-empty-text">
                    Give it a name to generate a new SSH key pair. Ed25519 is recommended for most servers.
                </p>
                <button
                    class="kf-btn kf-btn-primary kf-btn-lg"
                    style="margin-top: 24px"
                    :disabled="!ready"
                    @click="mode = 'new'"
                >
                    <Plus />
                    Generate key
                </button>
            </article>
        </div>

        <section class="kf-card kf-backupcard">
            <div class="kf-backuprow">
                <div class="kf-backupleft">
                    <span class="kf-backupic">
                        <Cloud class="kf-ic-lg" />
                    </span>
                    <div>
                        <h3 class="kf-backuptitle">
                            Cloudflare R2
                            <span :class="backupPill">
                                {{ !connected ? 'Not configured' : latest ? latest.status : 'No backups' }}
                            </span>
                        </h3>
                        <p class="kf-backuptext">{{ backupText }}</p>
                    </div>
                </div>
                <Form v-slot="{ errors, processing }" class="kf-backupform" action="/backups" method="post">
                    <button class="kf-btn kf-btn-ghost" :disabled="!ready || !connected || processing || pending">
                        <CloudUpload />
                        Back up now
                    </button>
                    <p v-if="errors.backup" role="alert" class="kf-error">{{ errors.backup }}</p>
                </Form>
            </div>
            <template v-if="backups?.length">
                <button class="kf-copybtn" style="margin-top: 16px" @click="history = !history">
                    <History class="kf-ic-sm" />
                    {{ history ? 'Hide' : 'Show' }} recent backups
                </button>
                <ul v-if="history" class="kf-historylist">
                    <li v-for="b in backups" :key="b.id">
                        <span>{{ new Date(b.createdAt).toLocaleString() }}</span>
                        <span :class="statusPill(b.status)">{{ b.status }}</span>
                    </li>
                </ul>
            </template>
        </section>
        <KeyDialog v-if="mode" :email="email" :mode="mode" :item="item" @close="closeDialog" />
    </Layout>
</template>
