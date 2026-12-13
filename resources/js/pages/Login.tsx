import { Form, Head } from '@inertiajs/react';
import { ArrowRight, ShieldCheck, KeyRound } from 'lucide-react';
import Brand from '../Brand';

export default function Login() {
    return (
        <main className="login">
            <Head title="Sign in · Keyfolio" />
            <section className="poster">
                <Brand />
                <div className="orbit" aria-hidden="true">
                    <i />
                    <i />
                    <i />
                    <div>
                        <KeyRound size={114} strokeWidth={1.2} />
                    </div>
                </div>
                <div>
                    <p className="eyebrow">SSH KEY MANAGER</p>
                    <h1>
                        One home for
                        <br />
                        your SSH keys.
                    </h1>
                </div>
            </section>
            <section className="signin">
                <div>
                    <div className="mobile-brand">
                        <Brand />
                    </div>
                    <p className="eyebrow">PRIVATE WORKSPACE</p>
                    <h2>Sign in</h2>
                    <p>Enter your account details to open your vault.</p>
                    <Form action="/login" method="post" resetOnError={['password']}>
                        {({ errors, processing }) => (
                            <>
                                <label>
                                    Email address
                                    <input
                                        name="email"
                                        type="email"
                                        autoComplete="email"
                                        required
                                        placeholder="you@example.com"
                                    />
                                </label>
                                <label>
                                    Password
                                    <input
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        required
                                        placeholder="Enter your password"
                                    />
                                </label>
                                {(errors.email || errors.password) && (
                                    <p role="alert">{errors.email || errors.password}</p>
                                )}
                                <button className="primary" disabled={processing}>
                                    {processing ? 'Signing in…' : 'Sign in'}
                                    <ArrowRight size={17} />
                                </button>
                            </>
                        )}
                    </Form>
                    <small>
                        <ShieldCheck size={16} /> Private keys are encrypted at rest
                    </small>
                </div>
            </section>
        </main>
    );
}
