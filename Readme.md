# DNS Query

DNS AI answers DNS TXT queries through OpenRouter. The default model, `openrouter/free`, routes requests to available free models.

### Usage

DNS Query:

`dig @dns.auenkr.com -p 9005 +short TXT "write query with periods"`

Answers fit in one DNS TXT string of up to 255 bytes.

Output:

`No query provided.`

Example:

DNS Query:

`dig @localhost +short TXT what.is.dns` // Any question

Output:

`The Domain Name System translates domain names to IP addresses.`

DNS Query:

`dig @localhost +short TXT what.is.100.times.30`

Output:

`"3000"`

![example](./public/image.png)

> Inspire from:

Github: `https://github.com/knadh/dns.toys`

It only support limit no of query.

### My Goal: Instead of manually calculating particular query, use LLM to answer that query

Pros: Can answer almost any query.

Cons: It will be very slow.

## How to run locally

Copy the sample environment file to configure the DNS server.

```sh
cp sample.env .env
```

Set `OPENROUTER_API_KEY` in `.env` to a key from your OpenRouter account. `MODEL_NAME` defaults to `openrouter/free`, and the server listens on the standard DNS port, UDP `53`. [OpenRouter API keys](https://openrouter.ai/settings/keys)

### Docker Compose

```sh
docker compose up --build
```

### Docker Hub image

```sh
docker run --rm --env-file .env -p 53:53/udp auenkr/dns-ai:latest
```

If you set a different `PORT`, adjust the `-p` mapping to match it.

### Go

```sh
go run .
```

For a native run without privileges to bind port `53`, set `PORT=5353` in `.env` and pass `-p 5353` to `dig`.
