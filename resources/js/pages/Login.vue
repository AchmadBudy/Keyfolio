<script setup lang="ts">
import { Form, Head } from '@inertiajs/vue3';
import { ArrowRight, ShieldCheck, KeyRound } from '@lucide/vue';
import Brand from '../Brand.vue';
</script>

<template>
    <main class="login">
        <Head title="Sign in · Keyfolio" />
        <section class="poster">
            <Brand />
            <div class="orbit" aria-hidden="true">
                <i />
                <i />
                <i />
                <div>
                    <KeyRound :size="114" :strokeWidth="1.2" />
                </div>
            </div>
            <div>
                <p class="eyebrow">SSH KEY MANAGER</p>
                <h1>
                    One home for
                    <br />
                    your SSH keys.
                </h1>
            </div>
        </section>
        <section class="signin">
            <div>
                <div class="mobile-brand">
                    <Brand />
                </div>
                <p class="eyebrow">PRIVATE WORKSPACE</p>
                <h2>Sign in</h2>
                <p>Enter your account details to open your vault.</p>
                <Form v-slot="{ errors, processing }" action="/login" method="post" :resetOnError="['password']">
                    <label>
                        Email address
                        <input name="email" type="email" autocomplete="email" required placeholder="you@example.com" />
                    </label>
                    <label>
                        Password
                        <input
                            name="password"
                            type="password"
                            autocomplete="current-password"
                            required
                            placeholder="Enter your password"
                        />
                    </label>
                    <p v-if="errors.email || errors.password" role="alert">{{ errors.email || errors.password }}</p>

                    <button class="primary" :disabled="processing">
                        {{ processing ? 'Signing in…' : 'Sign in' }}
                        <ArrowRight :size="17" />
                    </button>
                </Form>
                <small> <ShieldCheck :size="16" /> Private keys are encrypted at rest </small>
            </div>
        </section>
    </main>
</template>
