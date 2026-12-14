<script setup lang="ts">
import ThemeToggle from './ThemeToggle.vue';
import { useTheme } from './theme';
import { Link } from '@inertiajs/vue3';
import { KeyRound, LogOut, ShieldCheck, UserRound } from '@lucide/vue';
import { computed } from 'vue';

const props = defineProps<{ email: string; active: 'vault' | 'profile' }>();
const initial = computed(() => props.email.trim().charAt(0).toUpperCase() || '?');
const dark = useTheme();
</script>

<template>
    <div class="kf-scope" :style="{ colorScheme: dark === undefined ? 'light dark' : dark ? 'dark' : 'light' }">
        <div class="kf-shell">
            <aside class="kf-sidebar">
                <div class="kf-brandhead">
                    <Link href="/" class="kf-brandrow">
                        <span class="kf-logo">
                            <KeyRound />
                        </span>
                        <span>
                            <span class="kf-brandname">Keyfolio</span>
                            <span class="kf-brandsub">SSH key manager</span>
                        </span> </Link
                    ><ThemeToggle v-if="dark !== undefined" v-model="dark" />
                </div>

                <nav class="kf-nav" aria-label="Primary">
                    <Link
                        href="/"
                        :class="active === 'vault' ? 'kf-navlink is-active' : 'kf-navlink'"
                        :aria-current="active === 'vault' ? 'page' : undefined"
                    >
                        <KeyRound />
                        SSH keys
                    </Link>
                    <Link
                        href="/profile"
                        :class="active === 'profile' ? 'kf-navlink is-active' : 'kf-navlink'"
                        :aria-current="active === 'profile' ? 'page' : undefined"
                    >
                        <UserRound />
                        Profile
                    </Link>
                </nav>

                <div class="kf-spacer" />

                <div class="kf-sidecard">
                    <ShieldCheck />
                    <p class="kf-sidecard-title">Encrypted at rest</p>
                    <p class="kf-sidecard-text">Private keys are sealed with AES-256-GCM before they touch SQLite.</p>
                </div>

                <div class="kf-userrow">
                    <span class="kf-avatar" aria-hidden="true">{{ initial }}</span>
                    <span class="kf-useremail" :title="email">{{ email }}</span>
                    <Link
                        href="/logout"
                        method="post"
                        as="button"
                        title="Sign out"
                        aria-label="Sign out"
                        class="kf-iconbtn"
                    >
                        <LogOut />
                    </Link>
                </div>
            </aside>

            <div class="kf-maincol">
                <header class="kf-mobilebar">
                    <Link href="/" class="kf-brandrow">
                        <span class="kf-logo">
                            <KeyRound />
                        </span>
                        <span class="kf-brandname">Keyfolio</span>
                    </Link>
                    <div class="kf-mobileactions">
                        <ThemeToggle v-if="dark !== undefined" v-model="dark" />
                        <Link href="/profile" aria-label="Profile" class="kf-iconbtn">
                            <UserRound />
                        </Link>
                        <Link href="/logout" method="post" as="button" aria-label="Sign out" class="kf-iconbtn">
                            <LogOut />
                        </Link>
                    </div>
                </header>

                <main class="kf-content">
                    <slot />
                </main>
            </div>
        </div>
    </div>
</template>
