<script setup lang="ts">
import { Form, Head } from '@inertiajs/vue3';
import { Check, Copy, LockKeyhole, ShieldCheck, UserRound } from '@lucide/vue';
import { ref, watchEffect } from 'vue';
import Layout from '../components/Layout.vue';

interface Props {
    displayName: string;
    email: string;
    archiveEmail: string;
}

const props = defineProps<Props>();
const nameInput = ref('');
const emailInput = ref('');
const copied = ref(false);
watchEffect(() => {
    nameInput.value = props.displayName;
    emailInput.value = props.email;
});

async function copyIdentity() {
    try {
        await navigator.clipboard.writeText(props.archiveEmail);
        copied.value = true;
    } catch {
        copied.value = false;
    }
    setTimeout(() => (copied.value = false), 2500);
}
</script>

<template>
    <Head title="Edit profile · Keyfolio" />
    <Layout :email="email" active="profile">
        <p class="kf-eyebrow">Account settings</p>
        <h1 class="kf-h1">Profile</h1>
        <p class="kf-sub">
            Update how you sign in. Your backup identity stays tied to the original email so older archives remain
            recoverable.
        </p>

        <div class="kf-profilegrid">
            <section class="kf-card kf-profilecard">
                <div class="kf-cardhead">
                    <span class="kf-cardic">
                        <UserRound class="kf-ic-lg" />
                    </span>
                    <div>
                        <h2 class="kf-cardtitle">Profile details</h2>
                        <p class="kf-cardsub">Name and login email</p>
                    </div>
                </div>

                <Form
                    v-slot="{ errors, processing, recentlySuccessful }"
                    class="kf-form"
                    action="/profile"
                    method="patch"
                    :resetOnSuccess="['current_password']"
                    :resetOnError="['current_password']"
                >
                    <label class="kf-label">
                        Display name
                        <input
                            class="kf-input"
                            name="name"
                            required
                            autocomplete="name"
                            v-model="nameInput"
                            :maxlength="100"
                        />
                    </label>
                    <p v-if="errors.name" role="alert" class="kf-error">{{ errors.name }}</p>

                    <label class="kf-label">
                        Login email
                        <input
                            class="kf-input"
                            type="email"
                            name="email"
                            required
                            autocomplete="email"
                            v-model="emailInput"
                            :maxlength="254"
                        />
                    </label>
                    <p v-if="errors.email" role="alert" class="kf-error">{{ errors.email }}</p>

                    <div class="kf-identity">
                        <div class="kf-identity-head">
                            <p class="kf-identity-label">
                                <ShieldCheck class="kf-ic-sm" />
                                Backup identity
                            </p>
                            <button type="button" class="kf-copybtn" @click="copyIdentity">
                                <Check v-if="copied" class="kf-ic-sm" />
                                <Copy v-else class="kf-ic-sm" />
                                {{ copied ? 'Copied' : 'Copy' }}
                            </button>
                        </div>
                        <code class="kf-identity-email">{{ archiveEmail }}</code>
                        <p class="kf-identity-note">
                            Stays the same when your login changes. Keep it for recovery on a new installation.
                        </p>
                    </div>

                    <label class="kf-label">
                        Current password
                        <input
                            class="kf-input"
                            type="password"
                            name="current_password"
                            required
                            autocomplete="current-password"
                        />
                    </label>
                    <p v-if="errors.current_password" role="alert" class="kf-error">{{ errors.current_password }}</p>

                    <div class="kf-formfoot">
                        <button class="kf-btn kf-btn-primary" :disabled="processing">Save changes</button>
                        <p v-if="recentlySuccessful" role="status" class="kf-success">
                            <Check />
                            Profile saved
                        </p>
                    </div>
                </Form>
            </section>

            <section class="kf-card kf-profilecard">
                <div class="kf-cardhead">
                    <span class="kf-cardic">
                        <LockKeyhole class="kf-ic-lg" />
                    </span>
                    <div>
                        <h2 class="kf-cardtitle">Change password</h2>
                        <p class="kf-cardsub">
                            Other sessions will be signed out. Downloaded files keep their own passphrases.
                        </p>
                    </div>
                </div>

                <Form
                    v-slot="{ errors, processing, recentlySuccessful }"
                    class="kf-form"
                    action="/profile/password"
                    method="put"
                    resetOnSuccess
                    resetOnError
                >
                    <label class="kf-label">
                        Current password
                        <input
                            class="kf-input"
                            type="password"
                            name="current_password"
                            required
                            autocomplete="current-password"
                        />
                    </label>
                    <p v-if="errors.current_password" role="alert" class="kf-error">{{ errors.current_password }}</p>

                    <label class="kf-label">
                        New password
                        <input
                            class="kf-input"
                            type="password"
                            name="password"
                            required
                            autocomplete="new-password"
                            :minlength="12"
                            placeholder="At least 12 characters"
                        />
                    </label>

                    <label class="kf-label">
                        Confirm new password
                        <input
                            class="kf-input"
                            type="password"
                            name="password_confirmation"
                            required
                            autocomplete="new-password"
                        />
                    </label>
                    <p v-if="errors.password" role="alert" class="kf-error">{{ errors.password }}</p>

                    <div class="kf-formfoot">
                        <button class="kf-btn kf-btn-primary" :disabled="processing">Update password</button>
                        <p v-if="recentlySuccessful" role="status" class="kf-success">
                            <Check />
                            Password changed
                        </p>
                    </div>
                </Form>
            </section>
        </div>
    </Layout>
</template>
