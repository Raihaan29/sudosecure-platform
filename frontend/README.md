# SudoSecure Frontend

SudoSecure is a browser-based file-sharing client focused on keeping file contents private from the storage service. The React application uses OpenPGP.js to create protected key pairs, encrypt files for selected recipients, and sign content before it is sent to an API.

This directory contains the frontend and a small in-memory mock API for local development. The companion Go API, with MySQL and optional S3-compatible storage, is in the sibling [`backend/`](../backend/) directory.

## Highlights

- Account registration and login flows, with optional passkey UI support.
- Browser-side OpenPGP key generation and passphrase-protected private-key storage.
- Multi-recipient file encryption and sender signatures.
- File listing, download, sharing, revocation, and audit-log views.
- A 50 MiB upload-size limit enforced by the client.

## Security model and limitations

Private keys are intended to remain in the browser, and file contents are encrypted before upload. The API receives ciphertext and metadata, not plaintext. Access-control changes govern retrieval only: adding a recipient after a file is encrypted does not give that recipient the key needed to decrypt it.

The included `mock-server.js` is strictly for local demos. It keeps data in memory, compares passwords without secure hashing, and issues unsigned mock tokens. Do not expose it to a network or use it for real accounts or files. For a real deployment, connect the frontend to the companion Go API, review its security configuration, and deploy it with HTTPS and production-grade authentication and operational controls. Passkey support and other integrations must also be verified against the real backend before relying on them.

## Technology

- React 18 and React Router
- Vite
- OpenPGP.js for client-side cryptography
- Axios for API requests
- Express and Multer for the local mock API

## Run locally with the mock API

Requirements: Node.js 20 or later and npm.

1. Install dependencies:

   ```powershell
   npm ci
   ```

2. In a terminal, start the mock API on port `3001`:

   ```powershell
   npm run mock-server
   ```

3. In a second terminal, start the Vite application on port `3000`:

   ```powershell
   npm run dev
   ```

4. Open [http://localhost:3000](http://localhost:3000). Vite proxies `/api` requests to the mock API.

The mock server resets its data whenever it restarts. See the [testing guide](./docs/testing.md) for a manual two-user upload and download walkthrough.

## Connect to the Go API

Set `VITE_API_BASE_URL` to the Go API origin when starting Vite, for example:

```powershell
$env:VITE_API_BASE_URL = "http://localhost:8081"
npm run dev
```

The Go API must be configured to allow the frontend's origin. See the [backend setup and configuration guide](../backend/docs/config.md).

## Validate changes

Create a production build:

```powershell
npm run build
```

For a registration-and-login smoke test through the Vite proxy, start both local servers as described above, then run:

```powershell
npm run test:e2e
```

The smoke test checks the mock API flow; it does not replace browser-based testing of encryption, passkeys, or real-backend integration. See the [getting-started guide](./docs/getting-started.md) for local setup.
