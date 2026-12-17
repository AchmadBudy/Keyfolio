import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/vue3';

if (typeof window !== 'undefined') {
    // Laravel expires the readable XSRF cookie alongside the HttpOnly session cookie.
    const hasToken = () => document.cookie.split('; ').some((cookie) => cookie.startsWith('XSRF-TOKEN='));
    let hadToken = hasToken();
    const checkSession = () => {
        if (hasToken()) {
            hadToken = true;
        } else if (hadToken && window.location.pathname !== '/login') {
            window.location.replace('/login');
        }
    };

    window.setInterval(checkSession, 10000);
    window.addEventListener('pageshow', checkSession);
    document.addEventListener('visibilitychange', checkSession);

    router.on('httpException', (event) => {
        const { status, headers } = event.detail.response;
        if (status === 401 || headers['x-csrf-error'] === 'token-mismatch') {
            event.preventDefault();
            window.location.replace('/login');
        }
    });
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#146953',
    },
});
