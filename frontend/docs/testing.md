# Testing SudoSecure

This guide covers a local demonstration using the frontend's in-memory mock API. It is not a production security test. The mock API loses its data on restart and does not provide production-grade password hashing or signed tokens.

## Start the local application

Use Node.js 20 or later. From the frontend repository:

```powershell
npm ci
```

In the first terminal, start the API:

```powershell
npm run mock-server
```

In a second terminal, start the frontend:

```powershell
npm run dev
```

Open [http://localhost:3000](http://localhost:3000). Vite serves the UI on port `3000` and proxies `/api` requests to the mock API on port `3001`.

## Automated smoke checks

With both servers running, execute the registration-and-login smoke test:

```powershell
npm run test:e2e
```

It generates a temporary OpenPGP public key, registers a uniquely named user, and verifies that login returns an access token. A failed request or unexpected response exits with a non-zero status.

Build the production frontend separately:

```powershell
npm run build
```

## Manual file-sharing walkthrough

1. Register Alice at `/register` with an email, account password, and key passphrase. The browser creates a key pair and stores the passphrase-protected private key locally.
2. Register Bob with a different username and passphrase.
3. Log in as Alice and upload a small test file, selecting Bob as a recipient.
4. Log out, log in as Bob, and download the shared file using Bob's key passphrase.
5. Try sharing the file with a user who was not selected during encryption. The mock API may update the access list, but that user cannot decrypt the file without having been included as a recipient at upload time.
6. Review the file's details and audit-log view.

Use throwaway accounts and non-sensitive test files only.

## Known mock-server limitations

- User, file, and audit data exists only in process memory.
- Passwords are compared in plaintext and mock tokens are not cryptographically signed.
- The mock does not reproduce the production security properties of the Go API.
- This smoke test covers registration and login only; it does not validate the browser UI, cryptographic interoperability, passkeys, or real-backend behavior.

For production API setup, see the [companion Go backend](https://github.com/FatGrizzly/sudosecure) and its security/configuration documentation.
