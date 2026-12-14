<script setup lang="ts">
import ThemeToggle from '../components/ThemeToggle.vue';
import { useTheme } from '../components/theme';
import { Form, Head, Link } from '@inertiajs/vue3';
import { ArrowRight, Cloud, KeyRound, ShieldCheck } from '@lucide/vue';
const dark = useTheme();
</script>

<template>
    <Head title="Sign in · Keyfolio" />
    <main class="kf-scope" :style="{ colorScheme: dark === undefined ? 'light dark' : dark ? 'dark' : 'light' }">
        <div class="kf-login">
            <section class="kf-loginleft">
                <div class="kf-glow kf-glow-a" aria-hidden="true" />
                <div class="kf-glow kf-glow-b" aria-hidden="true" />

                <div class="kf-z">
                    <Link href="/login" class="kf-brandrow">
                        <span class="kf-logo">
                            <KeyRound />
                        </span>
                        <span class="kf-brandname">Keyfolio</span>
                    </Link>
                </div>

                <div class="kf-z" style="padding: 64px 0">
                    <p class="kf-eyebrow">SSH key manager</p>
                    <h1 class="kf-login-h">One home for your <span class="kf-acc">SSH keys.</span></h1>

                    <div class="kf-term">
                        <div class="kf-termhead">
                            <span class="kf-dot kf-dot-r" />
                            <span class="kf-dot kf-dot-y" />
                            <span class="kf-dot kf-dot-g" />
                            <span class="kf-termtitle">ssh — bash</span>
                        </div>
                        <div class="kf-termbody">
                            <p><span class="kf-t-acc">$</span> ssh-keygen -t ed25519 -C "laptop"</p>
                            <p class="kf-t-dim">Generating public/private ed25519 key pair…</p>
                            <p class="kf-t-dim">Your identification has been saved in ~/.ssh/id_ed25519</p>
                            <p>
                                SHA256:<span class="kf-t-acc">••••••••••••••••••••••••••••</span
                                ><span class="kf-t-ok">verified</span>
                            </p>
                        </div>
                    </div>

                    <div class="kf-features">
                        <div class="kf-feature">
                            <ShieldCheck class="kf-ic-lg" />
                            <p class="kf-feature-t">AES-256-GCM</p>
                            <p class="kf-feature-s">Encrypted at rest</p>
                        </div>
                        <div class="kf-feature">
                            <Cloud class="kf-ic-lg" />
                            <p class="kf-feature-t">R2 backups</p>
                            <p class="kf-feature-s">Verified archives</p>
                        </div>
                        <div class="kf-feature">
                            <KeyRound class="kf-ic-lg" />
                            <p class="kf-feature-t">3 algorithms</p>
                            <p class="kf-feature-s">Ed25519 · ECDSA · RSA</p>
                        </div>
                    </div>
                </div>

                <p class="kf-z kf-sectionlabel" style="letter-spacing: 0.22em">Self-hosted · Private vault</p>
            </section>

            <section class="kf-loginright">
                <div class="kf-login-theme"><ThemeToggle v-if="dark !== undefined" v-model="dark" /></div>
                <div class="kf-glow kf-glow-b" aria-hidden="true" />
                <div class="kf-loginbox">
                    <div class="kf-mobilebrand">
                        <Link href="/login" class="kf-brandrow">
                            <span class="kf-logo">
                                <KeyRound />
                            </span>
                            <span class="kf-brandname">Keyfolio</span>
                        </Link>
                    </div>

                    <h2 class="kf-login-title">Sign in</h2>
                    <p class="kf-sub">Enter your account details to open your vault.</p>

                    <Form
                        v-slot="{ errors, processing }"
                        class="kf-form"
                        style="margin-top: 32px"
                        action="/login"
                        method="post"
                        :resetOnError="['password']"
                    >
                        <label class="kf-label">
                            Email address
                            <input
                                class="kf-input"
                                name="email"
                                type="email"
                                autocomplete="email"
                                required
                                placeholder="you@example.com"
                            />
                        </label>
                        <label class="kf-label">
                            Password
                            <input
                                class="kf-input"
                                name="password"
                                type="password"
                                autocomplete="current-password"
                                required
                                placeholder="Enter your password"
                            />
                        </label>
                        <p v-if="errors.email || errors.password" role="alert" class="kf-error">
                            {{ errors.email || errors.password }}
                        </p>
                        <button class="kf-btn kf-btn-primary kf-btn-block" :disabled="processing">
                            {{ processing ? 'Signing in…' : 'Sign in' }}
                            <ArrowRight />
                        </button>
                    </Form>

                    <p class="kf-secure-note">
                        <ShieldCheck class="kf-ic-sm" />
                        Private keys are encrypted at rest
                    </p>
                </div>
            </section>
        </div>
    </main>
</template>
