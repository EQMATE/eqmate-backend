# EQMate Backend

Backend infrastructure for EQMate - Equipment Borrowing and Tracking System.

## Tech Stack

- Go 1.27.4
- Gin
- PostgreSQL 17
- MinIO AIStor
- Docker & Docker Compose

## Prerequisites

Install the following tools before starting:

- Go 1.27.4
- Docker Engine
- Docker Compose
- MinIO Client (`mc`)

## 1. Clone Repository

```bash
git clone <REPOSITORY_URL>
cd eqmate-backend
```

## 2. Environment Configuration

Create your local environment file:

```bash
cp .env.example .env
```

Edit `.env` and configure your own credentials.

Important MinIO variables:

```env
MINIO_ENDPOINT=127.0.0.1:9000
MINIO_ROOT_USER=<your-root-user>
MINIO_ROOT_PASSWORD=<your-root-password>

MINIO_ACCESS_KEY=eqmate-app
MINIO_SECRET_KEY=<your-app-secret>
MINIO_BUCKET=eqmate
MINIO_USE_SSL=false
MINIO_CREATE_BUCKET=false
```

Never commit `.env` or share credentials.

## 3. MinIO License

Place your MinIO AIStor license file at:

```text
minio/minio.license
```

The license must be obtained separately. Do not commit or share the license file.

## 4. Start Infrastructure

Start PostgreSQL and MinIO:

```bash
docker compose up -d
```

## 5. Access MinIO Console

Open:

```text
http://localhost:9001
```

Log in using `MINIO_ROOT_USER` and `MINIO_ROOT_PASSWORD` from `.env`.

Create a bucket named:

```text
eqmate
```

## 6. Configure MinIO App User

Load environment variables:

```bash
set -a
source .env
set +a
```

Configure MinIO Client with Root credentials:

```bash
mc alias set eqmate http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"
```

Create the application policy:

```bash
mc admin policy create eqmate eqmate-app-policy minio/eqmate-app-policy.json
```

and then create your own App Secret Key.

Save the generated key securely. Then create the App User:

```bash
read -rsp "Enter App Secret Key: " MINIO_SECRET_KEY
echo
mc admin user add eqmate eqmate-app "$MINIO_SECRET_KEY"
unset MINIO_SECRET_KEY
```

Attach the policy:

```bash
mc admin policy attach eqmate eqmate-app-policy --user eqmate-app
```

Verify the user:

```bash
mc admin user info eqmate eqmate-app
```

Update `.env` with the App User credentials:

```env
MINIO_ACCESS_KEY=eqmate-app
MINIO_SECRET_KEY=<generated-app-secret>
```

## 7. Verify MinIO Connection

Configure an alias using App User credentials:

```bash
read -rsp "Enter App Secret Key: " MINIO_SECRET_KEY
echo
mc alias set eqmate-app http://127.0.0.1:9000 eqmate-app "$MINIO_SECRET_KEY"
unset MINIO_SECRET_KEY
```

Test bucket access:

```bash
mc ls eqmate-app/eqmate
```

## 8. Run Go Backend

Download dependencies:

```bash
go mod download
```

Run the API:

```bash
go run ./cmd/api
```

Default API address:

```text
http://localhost:8080
```
