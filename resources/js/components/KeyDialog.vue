<script setup lang="ts">
import { Form } from '@inertiajs/vue3';
import { Download, X } from '@lucide/vue';
import { computed, onMounted, ref, useTemplateRef } from 'vue';
import type { Key, Mode } from '../vault';

const props = defineProps<{ mode: Mode; item?: Key; email: string }>();
const emit = defineEmits<{ close: [] }>();
const dialog = useTemplateRef('dialog');
const accountPassword = useTemplateRef('accountPassword');
const phrase = useTemplateRef('phrase');
const confirmation = useTemplateRef('confirmation');
const comment = useTemplateRef('comment');
const keyName = ref(props.mode === 'rename' ? props.item?.name : '');
const protect = ref(true);
const message = ref('');
const busy = ref(false);
const path = computed(() => '/keys/' + String(props.item?.id));
onMounted(() => dialog.value?.showModal());

function useEmail() {
    if (comment.value) {
        comment.value.value = props.email;
        comment.value.focus();
    }
}
const titles = { new: 'New SSH key', rename: 'Rename key', delete: 'Delete key', download: 'Download private key' };
async function download() {
    const field = accountPassword.value;
    if (protect.value) {
        if (!phrase.value?.reportValidity() || !confirmation.value?.reportValidity()) return;
        if (!phrase.value.value.trim() || new TextEncoder().encode(phrase.value.value).length > 1024) {
            message.value = 'Use a non-empty passphrase up to 1024 bytes.';
            return;
        }
        if (phrase.value.value !== confirmation.value.value) {
            message.value = 'Passphrases must match.';
            return;
        }
    }
    const passphrase = protect.value ? phrase.value?.value : '';
    if (!field?.reportValidity()) return;
    busy.value = true;
    const password = field.value;
    field.value = '';
    try {
        const token =
            document.cookie
                .split('; ')
                .find((c) => c.startsWith('XSRF-TOKEN='))
                ?.slice('XSRF-TOKEN='.length) ?? '';
        const res = await fetch(path.value + '/download', {
            method: 'POST',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-XSRF-TOKEN': decodeURIComponent(token),
            },
            body: JSON.stringify({
                password,
                protect: protect.value,
                passphrase,
                passphrase_confirmation: protect.value ? confirmation.value?.value : '',
            }),
            cache: 'no-store',
        });
        if (res.status === 401 || res.headers.get('X-CSRF-Error') === 'token-mismatch') {
            window.location.replace('/login');
            return;
        }
        if (!res.ok || !res.headers.get('content-disposition')?.startsWith('attachment')) {
            message.value =
                res.status === 422
                    ? 'Check your account password and file passphrase.'
                    : res.status === 429
                      ? 'Too many attempts. Try again in a minute.'
                      : 'Download unavailable. Check your session and retry.';
            return;
        }
        const link = document.createElement('a');
        link.href = URL.createObjectURL(await res.blob());
        link.download = res.headers.get('content-disposition')?.match(/filename=(id_[a-z0-9_-]+)/)?.[1] ?? 'id_ssh';
        link.click();
        setTimeout(() => URL.revokeObjectURL(link.href), 1000);
        emit('close');
    } catch {
        message.value = 'Connection failed. Try again.';
    } finally {
        busy.value = false;
    }
}
</script>

<template>
    <dialog ref="dialog" class="kf-dialog" @cancel="emit('close')" :aria-label="titles[mode]">
        <div class="kf-dlg-head">
            <div>
                <p class="kf-dlg-eyebrow">Keyfolio</p>
                <h2 class="kf-dlg-title">{{ titles[mode] }}</h2>
            </div>
            <button class="kf-iconbtn" aria-label="Close" @click="emit('close')">
                <X />
            </button>
        </div>

        <div class="kf-dlg-body">
            <template v-if="mode === 'download'">
                <p class="kf-dlg-text">
                    Download <b>{{ item?.name }}</b> in OpenSSH format. Keep the file private and set permissions to
                    <code>chmod 600</code>.
                </p>
                <div class="kf-dlg-fields">
                    <label class="kf-label">
                        Account password
                        <input
                            class="kf-input"
                            type="password"
                            required
                            autocomplete="current-password"
                            ref="accountPassword"
                            @keydown.enter="!busy && download()"
                        />
                    </label>
                    <label class="kf-check">
                        <input type="checkbox" v-model="protect" :disabled="busy" @change="message = ''" />
                        Protect file with a passphrase
                    </label>
                    <template v-if="protect">
                        <small>Use a separate phrase for this file. Keyfolio won't save it.</small>
                        <label class="kf-label">
                            File passphrase
                            <input class="kf-input" ref="phrase" type="password" autocomplete="new-password" required />
                        </label>
                        <label class="kf-label">
                            Confirm passphrase
                            <input
                                class="kf-input"
                                ref="confirmation"
                                type="password"
                                autocomplete="new-password"
                                required
                                @keydown.enter="!busy && download()"
                            />
                        </label>
                    </template>
                    <p v-else class="kf-warning">Anyone with a copy of this file can use it without a passphrase.</p>
                </div>
                <p v-if="message" role="alert" class="kf-error" style="margin-top: 16px">{{ message }}</p>
                <button
                    class="kf-btn kf-btn-primary kf-btn-block"
                    style="margin-top: 24px"
                    :disabled="busy"
                    @click="download"
                >
                    Download file <Download />
                </button>
            </template>

            <Form
                v-else
                class="kf-form"
                v-slot="{ errors, processing }"
                :action="mode === 'new' ? '/keys' : path"
                :method="mode === 'new' ? 'post' : mode === 'rename' ? 'patch' : 'delete'"
                @success="emit('close')"
            >
                <p v-if="mode === 'delete'" class="kf-dlg-text">
                    Type <b>{{ item?.name }}</b> to confirm. Older backups may retain this key. Remove the public key
                    from your servers separately to revoke access.
                </p>
                <p v-else class="kf-dlg-text">
                    {{
                        mode === 'new'
                            ? 'Only a name is required. Choose file protection when you download the private key.'
                            : 'The key pair and fingerprint will stay the same.'
                    }}
                </p>
                <label class="kf-label">
                    Key name
                    <input
                        class="kf-input"
                        name="name"
                        required
                        :maxlength="100"
                        v-model="keyName"
                        :placeholder="mode === 'new' ? 'e.g. work-laptop' : ''"
                    />
                </label>
                <template v-if="mode === 'new'">
                    <label class="kf-label">
                        Key type
                        <select class="kf-input" name="algorithm">
                            <option value="ed25519">Ed25519 (recommended)</option>
                            <option value="ecdsa-p384">ECDSA P-384</option>
                            <option value="rsa4096">RSA 4096</option>
                        </select>
                    </label>
                    <p v-if="errors.algorithm" role="alert" class="kf-error">{{ errors.algorithm }}</p>
                    <label class="kf-label">
                        Public comment <small>Optional</small>
                        <input
                            class="kf-input"
                            ref="comment"
                            name="comment"
                            :maxlength="255"
                            placeholder="Email or device label"
                        />
                    </label>
                    <div class="kf-dlg-help">
                        <small>Visible at the end of your public key.</small>
                        <button type="button" class="kf-copybtn" @click="useEmail">Use my email</button>
                    </div>
                    <p v-if="errors.comment" role="alert" class="kf-error">{{ errors.comment }}</p>
                </template>
                <p v-if="errors.name" role="alert" class="kf-error">{{ errors.name }}</p>
                <button
                    :class="
                        mode === 'delete' ? 'kf-btn kf-btn-danger kf-btn-block' : 'kf-btn kf-btn-primary kf-btn-block'
                    "
                    :disabled="processing"
                >
                    {{ mode === 'new' ? 'Generate key' : titles[mode] }}
                </button>
            </Form>
        </div>
    </dialog>
</template>
