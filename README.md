# rufs-iso8583router-go
Go ISO8583 compliance financial messages router, using openapi and rest fullstack utilities (RUFS)

You need podman (or docker) and podman-compose (or docker-compose).

Podman is my preferency because run in user-space.

Requires browser with support to dynamic ES6 modules (tested with Chrome versions >= 64)

## Build webapp (WASM)

Open terminal and execute:
```
git clone https://github.com/alexsandrostefenon/rufs-nfe-rust &&
cd rufs-nfe-rust &&
podman build -t rust-runtime -f runtime.Dockerfile &&
podman build -v $PWD:$PWD -t rust-build --build-arg working_dir=$PWD -f build.Dockerfile &&
podman run --rm -v $PWD:$PWD -w $PWD -it rust-build wasm-pack build --target web &&
cd $OLDPWD &&
echo "Setup of webapp is done !";
```

## Containerized application

Open terminal and clone this repository with :
```
git clone https://github.com/alexsandrostefenon/rufs-iso8583router-go
```

### Setup build and testing environment
```
cd rufs-iso8583router-go
```
Edit ".env" with your personal data and execute:
```
podman-compose up -d registry &&
podman-compose up -d postgres &&
podman-compose up -d redis &&
podman-compose up -d nginx &&
sleep 15 &&
export $(cat .env | grep -v 'POSTGRES_INITDB_ARGS' | xargs) &&
podman exec -it postgres psql postgresql://postgres:$POSTGRES_PASSWORD@localhost:$PGPORT/template1 -c "CREATE USER $PGUSER WITH CREATEDB LOGIN PASSWORD '$PGPASSWORD'" &&
podman exec -it postgres psql postgresql://postgres:$POSTGRES_PASSWORD@localhost:$PGPORT/template1 -c "CREATE DATABASE iso8583router WITH OWNER $PGUSER" &&
podman build -t go-runtime -f runtime.Dockerfile &&
podman build -v $PWD:$PWD -t go-build --build-arg working_dir=$PWD -f build.Dockerfile &&
echo "Setup of containerized environment is done !";
```

### Run

To build container image and run service:
```
cp -rf ../rufs-nfe-rust/webapp ./ &&
cp -rf ../rufs-nfe-rust/pkg ./ &&
podman-compose down rufs-iso8583router &&
./build.sh &&
podman-compose up -d rufs-iso8583router
```

## Web application

In EcmaScript2017 compliance browser open url

`http://localhost:8080/iso8583router/`

For custom service configuration or user edition, use user 'admin' with password of first login.
