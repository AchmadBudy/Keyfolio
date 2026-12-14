<script setup lang="ts">
import { Form } from '@inertiajs/vue3';
import { Download, X } from '@lucide/vue';
import { computed, onMounted, ref, useTemplateRef } from 'vue';
import type { Key, Mode } from './vault';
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
    <dialog ref="dialog" @cancel="emit('close')" :aria-label="titles[mode]">
        <div class="row">
            <h2>{{ titles[mode] }}</h2>
            <button class="icon" aria-label="Close" @click="emit('close')">
                <X />
            </button>
        </div>
        <template v-if="mode === 'download'">
            <p>
                Download <b>{{ item?.name }}</b> in OpenSSH format. Keep the file private and set permissions to
                <code>chmod 600</code>.
            </p>
            <label>
                Account password
                <input
                    type="password"
                    required
                    autocomplete="current-password"
                    ref="accountPassword"
                    @keydown.enter="!busy && download()"
                />
            </label>
            <label class="switch-row">
                <input type="checkbox" v-model="protect" :disabled="busy" @change="message = ''" />
                Protect file with a passphrase
            </label>
            <template v-if="protect">
                <small>Use a separate phrase for this file. Keyfolio won’t save it.</small>
                <label>
                    File passphrase
                    <input ref="phrase" type="password" autocomplete="new-password" required />
                </label>
                <label>
                    Confirm passphrase
                    <input
                        ref="confirmation"
                        type="password"
                        autocomplete="new-password"
                        required
                        @keydown.enter="!busy && download()"
                    />
                </label>
            </template>
            <p v-else class="warning">Anyone with a copy of this file can use it without a passphrase.</p>

            <p v-if="message" role="alert">{{ message }}</p>
            <button class="primary" :disabled="busy" @click="download">Download file <Download /></button>
        </template>
        <Form
            v-else
            v-slot="{ errors, processing }"
            :action="mode === 'new' ? '/keys' : path"
            :method="mode === 'new' ? 'post' : mode === 'rename' ? 'patch' : 'delete'"
            @success="emit('close')"
        >
            <p v-if="mode === 'delete'">
                Type <b>{{ item?.name }}</b> to confirm. Older backups may retain this key. Remove the public key from
                your servers separately to revoke access.
            </p>
            <p v-else>
                {{
                    mode === 'new'
                        ? 'Only a name is required. Choose file protection when you download the private key.'
                        : 'The key pair and fingerprint will stay the same.'
                }}
            </p>
            <label>
                Key name
                <input
                    name="name"
                    required
                    :maxlength="100"
                    v-model="keyName"
                    :placeholder="mode === 'new' ? 'e.g. work-laptop' : ''"
                />
            </label>
            <template v-if="mode === 'new'">
                <label>
                    Key type
                    <select name="algorithm">
                        <option value="ed25519">Ed25519 (recommended)</option>
                        <option value="ecdsa-p384">ECDSA P-384</option>
                        <option value="rsa4096">RSA 4096</option>
                    </select>
                </label>
                <p v-if="errors.algorithm" role="alert">{{ errors.algorithm }}</p>
                <label>
                    Public comment <small>Optional</small>
                    <input ref="comment" name="comment" :maxlength="255" placeholder="Email or device label" />
                </label>
                <div class="comment-help">
                    <small>Visible at the end of your public key.</small>
                    <button type="button" class="copy" @click="useEmail">Use my email</button>
                </div>
                <p v-if="errors.comment" role="alert">{{ errors.comment }}</p>
            </template>
            <p v-if="errors.name" role="alert">{{ errors.name }}</p>
            <button :class="mode === 'delete' ? 'danger' : 'primary'" :disabled="processing">
                {{ mode === 'new' ? 'Generate key' : titles[mode] }}
            </button>
        </Form>
    </dialog>
</template>
