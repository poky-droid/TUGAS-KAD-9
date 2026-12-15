# TUGAS-KAD-9

## Run LabBorrow on Linux EC2

The `scripts/start-app.sh` script installs Go if it is missing, then starts the
backend. The Go server also serves the static frontend, so there is no separate
frontend process or `httpd` service to start. The application listens on port
8080.

### Launch a 2 GiB Linux EC2 instance

1. In the AWS Console, open **EC2 > Launch instance** and choose **Amazon Linux 2023**.
2. Select **t3.small** (2 GiB memory).
3. Create or select a key pair and keep its private key secure.
4. In the security group, allow **SSH (TCP 22) from My IP** and **Custom TCP
   (TCP 8080) from My IP**.
5. Review the price for the selected region and configuration before launching.
   EC2 compute, EBS storage, and public IPv4 usage may incur charges. Stop or
   terminate the instance when finished; stopping does not remove EBS storage.

### Copy the project and run it

Make the project files available on the EC2 instance (for example, clone the
repository if it is accessible from the instance). Then connect over SSH:

```sh
chmod 400 ~/Downloads/lab-key.pem
ssh -i ~/Downloads/lab-key.pem ec2-user@EC2_PUBLIC_DNS
```

From the project root on EC2, start the app:

```sh
bash scripts/start-app.sh
```

Open `http://EC2_PUBLIC_DNS:8080` in a browser. The script runs the server in
the foreground; press **Ctrl+C** in the SSH session to stop it.

## Deploy to Vercel

The repository is configured to serve the static frontend from `frontend/` and
the Go API through a Vercel Function. Import the repository in Vercel with the
project root set to the repository root, leave the build command empty, and use
`frontend` as the output directory (also configured in `vercel.json`). No
environment variables are required for the demo.

The application currently stores inventory and accounts in process memory.
Vercel Functions can restart or run in parallel, so changes and registered
accounts are not durable or shared between function instances. Use a persistent
database and production authentication before relying on this deployment for
real lab data.

## Twelve-Factor App: Codebase, Dependencies, Config

**Codebase.** One codebase tracked in Git (this repository) holds both the
frontend and the Go backend. The same codebase is deployed to several places
(Amazon EC2 and Vercel) instead of keeping a separate copy for each.

**Dependencies.** Declared explicitly in `go.mod` (module `lab-borrow`, Go
1.25.4). The backend uses only the Go standard library, so there are no
third-party packages to install. To fetch and verify dependencies on a new
machine, run `go mod download` (or `go mod tidy` after adding a package). The
frontend is plain HTML, CSS, and JavaScript and has no build dependencies.

**Config.** Settings that change between environments are read from
environment variables instead of being hard-coded:

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | Port the server listens on |
| `FRONTEND_DIR` | `../frontend` | Folder with the static frontend files |
| `ADMIN_PASSWORD` | `admin123` | Password of the seeded admin account |

For local development, copy the example file and load it before starting:

```sh
cp .env.example .env
set -a; source .env; set +a
bash scripts/start-app.sh
```

`.env` is ignored by Git. On Vercel, set the same variables under
**Project Settings > Environment Variables**.
