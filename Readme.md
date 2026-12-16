# DNS AI

Ask an LLM a question over DNS. DNS AI is a small DNS server written in Go. It answers `TXT` queries by sending the query name to a model on [OpenRouter](https://openrouter.ai) and returning the answer as a TXT record.

```sh
dig +short TXT @dns.auenkr.com what.is.100.times.30
"3000"
```

![example](./public/image.png)

Inspired by [knadh/dns.toys](https://github.com/knadh/dns.toys), which answers a fixed set of queries. DNS AI uses an LLM instead, so it can answer almost anything, at the cost of speed.

## Usage

The public server runs at `dns.auenkr.com` on the standard DNS port, UDP `53`.

```sh
dig +short TXT @dns.auenkr.com what.is.dns
dig +short TXT @dns.auenkr.com "Hi"
```

- Only `TXT` queries are answered. Other record types return `Only support TXT query`.
- Dots in the query name become spaces, so `what.is.dns` is sent to the model as `what is dns`.
- Each answer fits in a single TXT string of up to 255 bytes.
- Answers come from a live LLM call and usually take a few seconds. If `dig` times out, give it more time:

  ```sh
  dig +short +time=30 +tries=1 TXT @dns.auenkr.com what.is.dns
  ```

## Run it yourself

### 1. Configure

```sh
cp sample.env .env
```

Then set `OPENROUTER_API_KEY` in `.env`. You can create a key at [openrouter.ai/settings/keys](https://openrouter.ai/settings/keys).

| Variable | Required | Default | Description |
|---|---|---|---|
| `OPENROUTER_API_KEY` | Yes | — | Your OpenRouter API key. |
| `MODEL_NAME` | No | `openrouter/free` | The OpenRouter model ID. `openrouter/free` routes to any available free model, and some of them are slow. If queries time out, pin a fast model such as `nvidia/nemotron-3.5-super-vl:free`. |
| `PORT` | No | `53` | The UDP port the server listens on. |

### 2. Start the server

Pick one of these:

**Docker Compose**

```sh
docker compose up --build -d
```

**Docker Hub image** (`linux/amd64` and `linux/arm64`)

```sh
docker run -d --restart unless-stopped --env-file .env -p 53:53/udp auenkr/dns-ai:latest
```

If you change `PORT`, change the `-p` mapping to match.

**Go** (1.23+)

```sh
go run .
```

Binding port `53` needs root. For a native run without it, set `PORT=5353` in `.env`.

### 3. Query it

```sh
dig +short TXT @127.0.0.1 what.is.dns          # PORT=53
dig +short TXT @127.0.0.1 -p 5353 what.is.dns  # PORT=5353
```

## Deploying on a server

- **Open UDP 53** in your firewall and in your cloud provider's security list.
- **Port 53 already in use:** on Ubuntu, `systemd-resolved` listens on `127.0.0.53:53`. Bind the container to the server's own IP, for example `-p 10.0.0.5:53:53/udp`, instead of disabling the resolver.
- **Use a DNS-only record.** Point an `A` record at the server and turn off the Cloudflare proxy (grey cloud). The orange-cloud proxy only forwards HTTP/HTTPS, so it drops UDP 53.
- **Survive reboots:** run the container with a restart policy such as `unless-stopped`.

## Development

```sh
go test ./...
```

Docker images are built and pushed to Docker Hub on every push to `main` (see [`.github/workflows/docker-image.yaml`](.github/workflows/docker-image.yaml)).
