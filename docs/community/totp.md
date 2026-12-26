# Two-factor codes for password login

Users who log in with a password can also protect their account with a code from an authenticator app, such as Aegis, Google Authenticator or a password manager. Each user decides this for their own account. No license is needed.

Only password logins ask for the code. Logins through single sign-on do not: turn on two-factor login at the identity provider instead. API keys keep working without a code.

## Turn it on

1. Open **Settings → Account → Two-factor authentication** and choose **Turn on**.
2. Enter your password.
3. Scan the QR code with the app, or type the key into it. The QR code is drawn in your browser, the key is not sent anywhere else.
4. Enter the code that the app shows. The login does not change before this step.
5. Save the ten **recovery codes**. They are shown only once.

From then on, the login page asks for a code after the password. Sessions that are already open stay open.

The codes follow [RFC 6238](https://www.rfc-editor.org/rfc/rfc6238) with SHA-1, 6 digits and 30 seconds, which every app supports. A code is also accepted 30 seconds early or late. If codes are always refused, check the clocks of the server and the phone.

## Recovery codes

A recovery code replaces the code of the app, on the login page and in the settings. Each one works once. The settings page shows how many are left. **New recovery codes** makes ten new ones and cancels the old ones. This needs your password and a code.

**Turn off** also needs your password and a code. Changing or resetting the password does not turn two-factor codes off.

## A user lost the app and the recovery codes

An administrator opens **Settings → Members**, selects the user and chooses **Remove Two-Factor**. This needs the same permissions as making a password reset link. The user can then log in with the password alone, and set up two-factor codes again.

This does not work for your own account, or for the root user. If nobody can log in as administrator any more, delete the rows in the database of SigNoz:

```sql
DELETE FROM factor_totp_recovery_code WHERE factor_totp_id IN (
  SELECT id FROM factor_totp WHERE user_id IN (SELECT id FROM users WHERE email = 'jane@example.com')
);
DELETE FROM factor_totp WHERE user_id IN (SELECT id FROM users WHERE email = 'jane@example.com');
```

## Wrong codes

After 5 wrong codes, all codes of that user are refused for 15 minutes, also correct ones. Codes are only checked after the correct password, so somebody without the password cannot lock a user out.

| Error code | Status | Meaning |
|---|---|---|
| `totp_required` | 401 | The password is correct, and a code is needed |
| `totp_invalid_code` | 401 at the login, 400 in the settings | The code is wrong, expired, or was already used |
| `totp_too_many_attempts` | 429 | Too many wrong codes. `Retry-After` has the seconds to wait |

Scripts that log in with `POST /api/v2/sessions/email_password` send the code in the optional field `code`.

## Security

- **The secret of the app is stored unencrypted** in the table `factor_totp`, because SigNoz has no server-side encryption key. Whoever can read the database or a backup of it can make valid codes. They still need the password, which is stored as a hash. Protect the database and its backups.
- Recovery codes are random, with 80 bits, and only their hashes are stored.
- Each code of the app is accepted once, also when several requests arrive at the same time.
- Secrets and codes are not logged.
- A wrong password gets the same answer for users with and without two-factor codes.
