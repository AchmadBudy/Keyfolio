import { onMounted, ref, watch } from 'vue';

const storageKey = 'keyfolio.theme';

export function useTheme() {
    const dark = ref<boolean>();
    onMounted(() => {
        const systemDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
        try {
            const saved = localStorage.getItem(storageKey);
            dark.value = saved === null ? systemDark : saved === 'dark';
        } catch {
            dark.value = systemDark;
        }
        watch(dark, (value) => {
            try {
                localStorage.setItem(storageKey, value ? 'dark' : 'light');
            } catch {
                // The toggle still works when browser storage is blocked.
            }
        });
    });
    return dark;
}
