import { Form, Head, Link } from '@inertiajs/react';
import { ArrowLeft, LockKeyhole, UserRound } from 'lucide-react';
import Brand from '../Brand';

interface Props {
    displayName: string;
    email: string;
    archiveEmail: string;
}

export default function Profile({ displayName, email, archiveEmail }: Props) {
    return (
        <>
            <Head title="Edit profile · Keyfolio" />
            <header>
                <div className="shell row">
                    <Brand />
                    <Link className="profile-link" href="/">
                        <ArrowLeft />
                        Back to keys
                    </Link>
                </div>
            </header>
            <main className="shell workspace profile">
                <p className="eyebrow">ACCOUNT SETTINGS</p>
                <h1>Edit profile</h1>
                <section>
                    <h2>
                        <UserRound />
                        Profile details
                    </h2>
                    <Form
                        action="/profile"
                        method="patch"
                        resetOnSuccess={['current_password']}
                        resetOnError={['current_password']}
                    >
                        {({ errors, processing, recentlySuccessful }) => (
                            <>
                                <label>
                                    Display name
                                    <input
                                        name="name"
                                        required
                                        autoComplete="name"
                                        key={displayName}
                                        defaultValue={displayName}
                                        maxLength={100}
                                    />
                                </label>
                                {errors.name && <p role="alert">{errors.name}</p>}
                                <label>
                                    Login email
                                    <input
                                        type="email"
                                        name="email"
                                        required
                                        autoComplete="email"
                                        key={email}
                                        defaultValue={email}
                                        maxLength={254}
                                    />
                                </label>
                                {errors.email && <p role="alert">{errors.email}</p>}
                                <p className="recovery">
                                    Backup identity <b>{archiveEmail}</b> stays the same when your login changes. Keep
                                    it for recovery on a new installation.
                                </p>
                                <label>
                                    Current password
                                    <input
                                        type="password"
                                        name="current_password"
                                        required
                                        autoComplete="current-password"
                                    />
                                </label>
                                {errors.current_password && <p role="alert">{errors.current_password}</p>}
                                <div className="row">
                                    <button className="primary" disabled={processing}>
                                        Save changes
                                    </button>
                                    {recentlySuccessful && <p role="status">Profile saved</p>}
                                </div>
                            </>
                        )}
                    </Form>
                </section>
                <section>
                    <h2>
                        <LockKeyhole />
                        Change password
                    </h2>
                    <p>Other sessions will be signed out. Downloaded files keep their own passphrases.</p>
                    <Form action="/profile/password" method="put" resetOnSuccess resetOnError>
                        {({ errors, processing, recentlySuccessful }) => (
                            <>
                                <label>
                                    Current password
                                    <input
                                        type="password"
                                        name="current_password"
                                        required
                                        autoComplete="current-password"
                                    />
                                </label>
                                {errors.current_password && <p role="alert">{errors.current_password}</p>}
                                <label>
                                    New password
                                    <input
                                        type="password"
                                        name="password"
                                        required
                                        autoComplete="new-password"
                                        minLength={12}
                                        placeholder="At least 12 characters"
                                    />
                                </label>
                                <label>
                                    Confirm new password
                                    <input
                                        type="password"
                                        name="password_confirmation"
                                        required
                                        autoComplete="new-password"
                                    />
                                </label>
                                {errors.password && <p role="alert">{errors.password}</p>}
                                <div className="row">
                                    <button disabled={processing}>Update password</button>
                                    {recentlySuccessful && <p role="status">Password changed</p>}
                                </div>
                            </>
                        )}
                    </Form>
                </section>
            </main>
        </>
    );
}
