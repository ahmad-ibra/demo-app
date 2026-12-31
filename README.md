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

## Deploy with Helm

Install the chart in your current Kubernetes namespace. Choose the application
image independently of the chart version.

```sh
helm upgrade --install demo oci://registry-1.docker.io/amkia/demo-app \
  --version 0.1.0 --set-string image.tag=v3 --wait
kubectl port-forward svc/demo 18081:8080
```

In another terminal, run `curl -fsS http://127.0.0.1:18081/info`. Expect
`{"name":"demo-app","version":"v3"}`. Repeat the Helm command with a new
image tag to upgrade. Run `helm uninstall demo` to remove the release.

The [chart defaults](charts/demo-app/values.yaml) use image `v1`. Each release
has its own Service and Deployment. The readiness probe checks `GET /info`.
To test a checkout, use `./charts/demo-app` in place of the OCI URL and omit
`--version`.

### Publish a chart

Bump `version` in [Chart.yaml](charts/demo-app/Chart.yaml) whenever you change
the chart. Pull requests run lint, packaging and render checks. Merging chart
changes into `main` publishes the package with the existing Docker Hub credentials.
Chart versions use plain semantic versions such as `0.1.0`. Container images
use `v`-prefixed tags such as `v3`. The workflow refuses to overwrite an
existing tag. Publishing a new image requires no chart changes.
