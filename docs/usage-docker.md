---
layout: page
title: Docker
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Docker

We publish a [public Docker image `moov/metro2`](https://hub.docker.com/r/moov/metro2/) on Docker Hub with each tagged release of Metro2. No configuration is required to serve on `:8080`. We also have Docker images for [OpenShift](https://quay.io/repository/moov/metro2?tab=tags) published as `quay.io/moov/metro2`.

Moov Metro2 is dependent on Docker being properly installed and running on your machine. Ensure that Docker is running. If your Docker client has issues connecting to the service, review the [Docker getting started guide](https://docs.docker.com/get-started/).

```
docker ps
```
```
CONTAINER ID        IMAGE        COMMAND        CREATED        STATUS        PORTS        NAMES
```

Pull & start the Docker image:
```
docker pull moov/metro2:latest
docker run -p 8080:8080 moov/metro2:latest
```

Upload a file and validate it:
```
curl -X POST --form "file=@./test/testdata/packed_file.json" http://localhost:8080/validator
```
```
{"status":"valid file"}
```

Convert a file from JSON to raw Metro format:
```
curl -X POST --form "file=@./test/testdata/packed_file.json" --form "format=metro" http://localhost:8080/convert
```
The response is a packed Metro 2 file (`Content-Type: application/octet-stream`) that starts with binary block and record descriptor words (`01 72 00 00 01 6e 00 00`, then `HEADER`), not ASCII text. To get character-encoded records, add `--form "type=character"`.


Convert a file from raw Metro format to JSON:
```
curl -X POST --form "file=@./test/testdata/packed_file.dat" --form "format=json" http://localhost:8080/convert
```
```
{"header": {"blockDescriptorWord": 370,"recordDescriptorWord": 366,"recordIdentifier": "HEADER","transUnionProgramIdentifier": "5555555555","activityDate": "2002-08-20T00:00:00Z", ...
```

## Operating the container

The image is built `FROM scratch`. It holds the `metro2` binary, CA certificates and a non-root `moov` user, and the container runs as `moov`. The entrypoint is the `metro2` command line tool and the default command is `web`, so the arguments after the image name are `metro2` commands.

Run the server with Docker Compose (save as `compose.yaml`). This example serves on port 9000 with `web --port`:

```yaml
services:
  metro2:
    image: moov/metro2:latest
    command: ["web", "--port", "9000"]
    ports:
      - "9000:9000"
```

```
docker compose up -d
curl http://localhost:9000/health
```

The port is set only with `web --port`. The `metro2` server does not read it from an environment variable.

To run a command line command in Docker, put the command after the image name and mount your files into the container. This example validates a file from `test/testdata`:

```
docker run --rm -v "$PWD/test/testdata:/data:ro" moov/metro2:latest validator --input /data/packed_file.dat
docker compose run --rm metro2 version
```

The server writes uploads larger than 32 MB to temporary files in `/tmp`. Releases newer than v0.10.5 include a writable `/tmp`. For v0.10.5 and older images, add `--tmpfs /tmp` (or `tmpfs: ["/tmp"]` in Compose).

Because the image is `scratch`, it has no shell, `curl` or `wget`. A container `HEALTHCHECK` that runs a command in the container cannot work. Check `GET /health` from outside the container, for example with your orchestrator's HTTP probe.
