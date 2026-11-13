# VPS Setup Guide — TrendMerch

This is the historical VPS deployment guide. The current hosted setup is documented in [deployment.md](deployment.md); the GitHub workflows no longer deploy over SSH.

This guide covers the one-time setup needed on your DigitalOcean VPS and both GitHub repos before the CD pipelines can deploy automatically.

Both repos (`trendmerch-api` and `trendmerch-web`) deploy to the same VPS and share the same SSH key and Docker network.

## Prerequisites

- A DigitalOcean Droplet (Ubuntu 22.04+ recommended)
- Docker and Docker Compose installed on the Droplet
- Git installed on the Droplet

---

## 1. Create a Deploy User on the VPS

Don't deploy as root. Create a dedicated user with Docker access:

```bash
# On the VPS (as root)
adduser deploy
usermod -aG docker deploy
usermod -aG sudo deploy
```

## 2. Set Up SSH Key Authentication

Generate a dedicated deploy key (do this on your **local machine** or anywhere secure):

```bash
ssh-keygen -t ed25519 -C "github-actions-deploy" -f ~/.ssh/trendmerch_deploy_key -N ""
```

This creates two files:
- `~/.ssh/trendmerch_deploy_key` — **private key** (goes into GitHub Secrets on **both** repos)
- `~/.ssh/trendmerch_deploy_key.pub` — **public key** (goes on the VPS)

Copy the public key to the VPS:

```bash
# From your local machine
ssh-copy-id -i ~/.ssh/trendmerch_deploy_key.pub deploy@YOUR_VPS_IP
```

Or manually append it on the VPS:

```bash
# On the VPS (as deploy user)
mkdir -p ~/.ssh && chmod 700 ~/.ssh
echo "PASTE_PUBLIC_KEY_HERE" >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
```

## 3. Clone Both Repos on the VPS

```bash
# On the VPS (as deploy user)
sudo mkdir -p /opt/trendmerch-api /opt/trendmerch-web
sudo chown deploy:deploy /opt/trendmerch-api /opt/trendmerch-web

git clone git@github.com:TrendMerch/trendmerch-api.git /opt/trendmerch-api
git clone git@github.com:TrendMerch/trendmerch-web.git /opt/trendmerch-web
```

## 4. Create the Production Environment Files

### Backend (`trendmerch-api`)

```bash
cd /opt/trendmerch-api
cp .env.example .env
nano .env  # fill in production values
```

Key production values to change:

```env
APP_ENV=production
PORT=8080
CORS_ALLOWED_ORIGINS=https://yourdomain.com

JWT_SECRET=GENERATE_A_STRONG_SECRET_HERE
JWT_TTL=24h

TRENDMERCH_DB_HOST=psql_trendmerch
TRENDMERCH_DB_PORT=5432
TRENDMERCH_DB_DATABASE=trendmerch
TRENDMERCH_DB_USERNAME=trendmerch
TRENDMERCH_DB_PASSWORD=GENERATE_A_STRONG_PASSWORD_HERE
TRENDMERCH_DB_SCHEMA=public
TRENDMERCH_DB_SSLMODE=disable
```

The API container receives the rest of the settings from this file as well.
Configure the `R2_*` values before enabling product image uploads and keep
`PATHAO_ENABLED=false` until the courier credentials are ready.

Secure the file after editing it:

```bash
chmod 600 /opt/trendmerch-api/.env
```

### Frontend (`trendmerch-web`)

```bash
cd /opt/trendmerch-web
cp .env.production.example .env.production
nano .env.production  # fill in production values
```

```env
NEXT_PUBLIC_API_BASE_URL=https://api.yourdomain.com
NEXT_PUBLIC_SITE_URL=https://yourdomain.com
API_BASE_URL=http://app:8080
```

Secure the frontend environment file too:

```bash
chmod 600 /opt/trendmerch-web/.env.production
```

> **Note**: `API_BASE_URL` uses `http://app:8080` because `app` is the backend container name on the shared `trendmerch` Docker network.

## 5. First Manual Deploy — Backend First

The backend must start first because it creates the `trendmerch` Docker network and runs Postgres.

```bash
# Start the backend. Compose waits for PostgreSQL, runs Goose migrations, and
# starts the API only after the migrations succeed.
cd /opt/trendmerch-api
docker compose up -d --build --remove-orphans

# Verify it's running
docker compose ps
docker network ls | grep trendmerch
```

Then start the frontend:

```bash
cd /opt/trendmerch-web
docker compose --env-file .env.production up -d --build

# Verify
docker compose ps
curl http://localhost:3000
```

## 6. Add GitHub Secrets to Both Repos

The same 4 secrets go on **both** repos. Go to each repo → **Settings** → **Secrets and variables** → **Actions** → **New repository secret**.

| Secret Name | Value | Description |
|-------------|-------|-------------|
| `VPS_HOST` | `YOUR_VPS_IP` | The IP address or hostname of your Droplet |
| `VPS_USER` | `deploy` | The SSH user created in step 1 |
| `VPS_SSH_KEY` | Contents of `~/.ssh/trendmerch_deploy_key` | The **private** key (entire file contents including `-----BEGIN/END-----` lines) |
| `VPS_FINGERPRINT` | VPS ED25519 SHA256 fingerprint | Prevents connecting to an impersonated SSH host. |

To copy the private key:

```bash
cat ~/.ssh/trendmerch_deploy_key
```

Copy the **entire** output (including the `BEGIN` and `END` lines) and paste it as the value for `VPS_SSH_KEY`.

Read the VPS fingerprint from a trusted connection:

```bash
ssh trendmerch-deploy ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
```

For the current VPS, the fingerprint is:

```text
SHA256:QaSCAF4F7eVjl7nECV4nRFukHjh6rho/L0i/C8KFII0
```

> **Tip**: If both repos are under the same GitHub org, you can use **Organization Secrets** instead of duplicating them per-repo. Go to Org Settings → Secrets → Actions → add the secret and grant access to both repos.

## 7. Test the CD Pipelines

### Backend

```bash
cd /path/to/trendmerch-api
git commit --allow-empty -m "test: trigger CD pipeline"
git push origin main
```

### Frontend

```bash
cd /path/to/trendmerch-web
git commit --allow-empty -m "test: trigger CD pipeline"
git push origin main
```

Go to the **Actions** tab in each repo to watch the workflows.

---

## Deploy Order

On a fresh VPS, always deploy in this order:

1. **Backend** — creates the `trendmerch` Docker network and starts Postgres
2. **Frontend** — joins the existing network

For day-to-day pushes, each repo deploys independently. The order doesn't matter because the network already exists.

## Reverse Proxy and Firewall

The Compose files bind the API and frontend to the VPS loopback interface. Put
Caddy or Nginx in front of them:

- `https://yourdomain.com` proxies to `127.0.0.1:3000`
- `https://api.yourdomain.com` proxies to `127.0.0.1:8080`

Expose only SSH, HTTP, and HTTPS (`22`, `80`, and `443`) through the firewall.
PostgreSQL and the application ports should not be publicly reachable.

---

## Troubleshooting

### SSH connection fails

- Verify the key works manually: `ssh -i ~/.ssh/trendmerch_deploy_key deploy@YOUR_VPS_IP`
- Check the VPS firewall allows SSH (port 22): `ufw status`
- Ensure the public key is in `/home/deploy/.ssh/authorized_keys`

### Docker build fails on VPS

- Check available disk space: `df -h`
- Check Docker is running: `systemctl status docker`
- View build logs: `docker compose logs`

### Container starts but app unreachable

- Check container logs: `docker compose logs web` (frontend) or `docker compose logs app` (backend)
- Verify port mapping: `docker compose ps`
- Check if another process uses the port: `lsof -i :3000` or `lsof -i :8080`

### Network issues (frontend can't reach backend)

- Verify the network exists: `docker network ls | grep trendmerch`
- Verify both containers are on it: `docker network inspect trendmerch`
- Test connectivity from the web container: `docker compose exec web wget -qO- http://app:8080/health`

### Database issues

- Check Postgres logs: `cd /opt/trendmerch-api && docker compose logs psql_trendmerch`
- Verify the database is accepting connections: `docker compose exec psql_trendmerch pg_isready`
- Check the volume exists: `docker volume ls | grep psql_volume_trendmerch`
