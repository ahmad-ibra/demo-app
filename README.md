# demo-app

A Go HTTP server with one endpoint, `GET /info`, on port 8080. The version is
compiled into the binary and defaults to `dev`.

## Run locally

With Go 1.26 or later, run the tests and start the server.

```sh
go test ./...
go run -ldflags="-X main.version=v3" .
```

Alternatively, build and run the non-root container.

```sh
docker build --build-arg VERSION=v3 -t demo-app:v3 .
docker run --rm -p 127.0.0.1:18081:8080 demo-app:v3
```

In another terminal, use port 18081 for Docker or 8080 for `go run`.

```sh
curl -i http://127.0.0.1:18081/info
```

```json
{"name":"demo-app","version":"v3"}
```

Other paths return `404`. Other methods on `/info`, including `HEAD`, return
`405` with `Allow: GET`.

## Publish to Docker Hub

GitHub Actions runs Go tests, vet, and a container smoke test on pull requests,
pushes to `main`, and tags starting with `v`. Only successful release tags
publish an image.

1. Create a Docker Hub repository named `demo-app`.
2. In the GitHub repository's Actions settings under **Secrets and variables**,
   set the variable `DOCKERHUB_USERNAME` to your Docker Hub username and the
   secret `DOCKERHUB_TOKEN` to a Docker Hub access token with read and write access.
3. From the reviewed commit on `main`, push a new tag with one to three numeric
   components, such as `v1` or `v1.2.3`.

```sh
git switch main
git pull --ff-only
git tag v3
git push origin v3
```

The workflow publishes `<username>/demo-app:v3` for Linux on AMD64 and ARM64
and compiles the same `v3` tag into both binaries.
