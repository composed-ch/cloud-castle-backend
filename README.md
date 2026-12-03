# Cloud Castle Backend (in Go)

## Setup

Install Cloud Castle:

    go install github.com/composed-ch/cloud-castle-backend/cmd/cloud-castle@latest

Install goose (for SQL migrations):

    go install github.com/pressly/goose/v3/cmd/goose@latest

## Local Development

Run PostgreSQL as a local docker container:

    docker run -d -p 5432:5432 --name postgres -e POSTGRES_DB=cloud_castle -e POSTGRES_USER=cloud_castle -e POSTGRES_PASSWORD=topsecret postgres:15.9

Create the tables:

    cp sample.env .env
    goose up

Register a user and an API key (see below), then start the server:

    JWT_SECRET=dev go run ./cmd/cloud-castle

`.env` is only read by goose. The server reads its configuration from environment variables: `JWT_SECRET`, `POSTMARK_TOKEN` and `DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_NAME`, `DATABASE_USER`, `DATABASE_PASS`.

## Usage

Register a user:

```sh
go run cmd/register-user/main.go -username joe.doe -role teacher -password topsecret -tenant m999
```

Register users from a group YAML file:

```sh
go run cmd/register-group/main.go -file group.yaml -password topsecret -role student -tenant m999
```

Register an API key for a tenant:

```sh
go run cmd/add-api-key/main.go -tenant m999 -zone ch-gva-2 -key EXO… -secret SECRET…
```

Login (and store token):

```sh
curl -v -X POST localhost:8080/login -d '{"username": "alice", "password": "topsecret"}' | jq -r '.token' > token.txt
```

Use token:

```sh
curl -v localhost:8080/protected -H "Authorization: Bearer $(cat token.txt)"
```

## Deployment

Create an opearting system user called `cloud_castle`:

    $ sudo useradd -m -d /home/cloud_castle -s $(which bash) cloud_castle

Create the user and database called `cloud_castle`:

    $ sudo -u postgres psql
    =# create user cloud_castle;
    =# create database cloud_castle;
    =# grant all privileges on database cloud_castle to cloud_castle;
    =# \c cloud_castle postgres
    =# grant all on schema public to cloud_castle;

To use the database from the `cloud_castle` user:

    $ sudo -u cloud_castle psql cloud_castle

Create a unit file 

```ini
[Unit]
Description=Cloud Castle Backend
Documentation=https://github.com/composed-ch/cloud-castle-backend-go
After=network.target

[Service]
ExecStart=/home/cloud_castle/bin/cloud_castle
WorkingDirectory=/home/cloud_castle
EnvironmentFile=…
Type=simple
Restart=always

[Install]
WantedBy=multi-user.target
```

The environment file must set `JWT_SECRET`, the key for signing login tokens. The server refuses to start without it. Generate one with `openssl rand -base64 48`; changing it logs out all users.

## Goose

See [usage](https://github.com/pressly/goose?tab=readme-ov-file#usage) for detailed instructions.

Generate a new migration file:

```sh
goose create add_email_to_account sql
```

Apply the migration:

```sh
goose up
```

## Backup & Restore

Create a backup of the `cloud_castle` database on the server:

    sudo -u postgres pg_dump --clean cloud_castle | gzip > cloud_castle.sql.gz

Copy it down to the localhost:

    scp patrick@cloud-castle-mvp:cloud_castle.sql.gz .

Run PostgreSQL as a local docker container (same version as on the server) **without persistence**:

    docker run -p 5432:5432 --name postgres -e POSTGRES_DB=cloud_castle -e POSTGRES_USER=cloud_castle -e POSTGRES_PASSWORD=topsecret postgres:15.9

Run `psql` via container:

    docker exec -it postgres psql -U cloud_castle cloud_castle

Restore from dump:

    gunzip -c cloud_castle.sql.gz | docker exec -i postgres psql -U cloud_castle cloud_castle