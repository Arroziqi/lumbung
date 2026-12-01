// Public API of the identity feature (frontend architecture §2.1). Other code imports only
// from this file. Mirrors the backend module of the same name.
export { useLogout, useSession, type User } from './api/auth';
export { ForgotForm } from './ui/forgot-form';
export { ProfileSettings } from './ui/profile';
export { LoginForm } from './ui/login-form';
export { RegisterForm } from './ui/register-form';
export { ResetForm } from './ui/reset-form';
export { SessionGate } from './ui/session-gate';
