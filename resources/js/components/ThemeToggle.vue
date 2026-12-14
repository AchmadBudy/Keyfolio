<script setup lang="ts">
import { Moon, Sun } from '@lucide/vue';
import { computed } from 'vue';

const dark = defineModel<boolean>({ required: true });
const label = computed(() => (dark.value ? 'Switch to light mode' : 'Switch to dark mode'));
</script>

<template>
    <button type="button" class="kf-iconbtn" :aria-label="label" :title="label" @click="dark = !dark">
        <Sun v-if="dark" />
        <Moon v-else />
    </button>
</template>
