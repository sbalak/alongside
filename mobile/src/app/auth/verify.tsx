import { Redirect } from 'expo-router';

/** Magic-link verify is no longer used; password sign-in is the primary path. */
export default function VerifyRedirect() {
  return <Redirect href="/" />;
}
