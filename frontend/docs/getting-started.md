# SudoSecure quick start

This repository includes a React frontend and a local-only mock API. Use throwaway accounts and non-sensitive test files; the mock API is not suitable for production.

## Start the demo

Install dependencies:

```powershell
npm ci
```

In one terminal, start the mock API:

```powershell
npm run mock-server
```

In another terminal, start the frontend:

```powershell
npm run dev
```

Open [http://localhost:3000](http://localhost:3000), register two test users, then upload a file as one user with the other selected as a recipient. After logging in as the recipient, download the file and verify that it decrypts. See [`testing.md`](./testing.md) for a detailed walkthrough and limitations.

## Run checks

With both local servers running:

```powershell
npm run test:e2e
npm run build
```

For the Go API, setup, and production considerations, see the [backend repository](https://github.com/FatGrizzly/sudosecure).
