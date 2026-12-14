<script setup lang="ts">
import { Form, Head, Link } from '@inertiajs/vue3';
import { ArrowLeft, LockKeyhole, UserRound } from '@lucide/vue';
import { ref, watchEffect } from 'vue';
import Brand from '../Brand.vue';

interface Props {
    displayName: string;
    email: string;
    archiveEmail: string;
}

const props = defineProps<Props>();
const nameInput = ref('');
const emailInput = ref('');
watchEffect(() => {
    nameInput.value = props.displayName;
    emailInput.value = props.email;
});
</script>

<template>
    <Head title="Edit profile · Keyfolio" />
    <header>
        <div class="shell row">
            <Brand />
            <Link class="profile-link" href="/">
                <ArrowLeft />
                Back to keys
            </Link>
        </div>
    </header>
    <main class="shell workspace profile">
        <p class="eyebrow">ACCOUNT SETTINGS</p>
        <h1>Edit profile</h1>
        <section>
            <h2>
                <UserRound />
                Profile details
            </h2>
            <Form
                v-slot="{ errors, processing, recentlySuccessful }"
                action="/profile"
                method="patch"
                :resetOnSuccess="['current_password']"
                :resetOnError="['current_password']"
            >
                <label>
                    Display name
                    <input name="name" required autocomplete="name" v-model="nameInput" :maxlength="100" />
                </label>
                <p v-if="errors.name" role="alert">{{ errors.name }}</p>
                <label>
                    Login email
                    <input
                        type="email"
                        name="email"
                        required
                        autocomplete="email"
                        v-model="emailInput"
                        :maxlength="254"
                    />
                </label>
                <p v-if="errors.email" role="alert">{{ errors.email }}</p>
                <p class="recovery">
                    Backup identity <b>{{ archiveEmail }}</b> stays the same when your login changes. Keep it for
                    recovery on a new installation.
                </p>
                <label>
                    Current password
                    <input type="password" name="current_password" required autocomplete="current-password" />
                </label>
                <p v-if="errors.current_password" role="alert">{{ errors.current_password }}</p>
                <div class="row">
                    <button class="primary" :disabled="processing">Save changes</button>
                    <p v-if="recentlySuccessful" role="status">Profile saved</p>
                </div>
            </Form>
        </section>
        <section>
            <h2>
                <LockKeyhole />
                Change password
            </h2>
            <p>Other sessions will be signed out. Downloaded files keep their own passphrases.</p>
            <Form
                v-slot="{ errors, processing, recentlySuccessful }"
                action="/profile/password"
                method="put"
                resetOnSuccess
                resetOnError
            >
                <label>
                    Current password
                    <input type="password" name="current_password" required autocomplete="current-password" />
                </label>
                <p v-if="errors.current_password" role="alert">{{ errors.current_password }}</p>
                <label>
                    New password
                    <input
                        type="password"
                        name="password"
                        required
                        autocomplete="new-password"
                        :minlength="12"
                        placeholder="At least 12 characters"
                    />
                </label>
                <label>
                    Confirm new password
                    <input type="password" name="password_confirmation" required autocomplete="new-password" />
                </label>
                <p v-if="errors.password" role="alert">{{ errors.password }}</p>
                <div class="row">
                    <button :disabled="processing">Update password</button>
                    <p v-if="recentlySuccessful" role="status">Password changed</p>
                </div>
            </Form>
        </section>
    </main>
</template>
