# Proxy

## Forward Proxy

A forward proxy sits between **clients** and the internet. The client knows it's using a proxy.

**Use cases:** anonymity, access control, caching, bypassing geo-restrictions.

```mermaid
sequenceDiagram
    participant C as Client
    participant FP as Forward Proxy
    participant S as Server (Internet)

    C->>FP: Request (e.g., GET example.com)
    Note over FP: Applies rules (filtering, caching, auth)
    FP->>S: Forwards request on behalf of client
    S-->>FP: Response
    FP-->>C: Response (possibly cached)
```

- The **server** sees the proxy's IP, not the client's.
- The **client** explicitly configures the proxy.

---

## Reverse Proxy

A reverse proxy sits in front of **servers**. The client doesn't know it's talking to a proxy.

**Use cases:** load balancing, SSL termination, caching, security/WAF.

```mermaid
sequenceDiagram
    participant C as Client
    participant RP as Reverse Proxy
    participant S1 as Server 1
    participant S2 as Server 2

    C->>RP: Request (e.g., GET api.example.com)
    Note over RP: Routes based on path, load, health
    RP->>S1: Forward to chosen backend
    S1-->>RP: Response
    RP-->>C: Response
```

- The **client** thinks the proxy IS the server.
- The **server** is hidden behind the proxy.

---

## Side-by-Side Comparison

| | Forward Proxy | Reverse Proxy |
|--|--------------|---------------|
| **Sits in front of** | Clients | Servers |
| **Client aware?** | Yes (configured) | No (transparent) |
| **Hides** | Client identity | Server identity |
| **Common tools** | Squid, mitmproxy | Nginx, HAProxy, Envoy, Traefik |
| **Example** | Corporate proxy, VPN | CDN, API gateway, load balancer |

---

## Running

Start all services:

```bash
docker compose up --build
```

This starts:
| Service | Port |
|---------|------|
| backend-1 | 8081 |
| backend-2 | 8082 |
| forward-proxy | 9001 |
| reverse-proxy | 9000 |

---

### Forward Proxy

Set the proxy env variable so curl routes through the forward proxy:

```bash
export http_proxy="http://127.0.0.1:9001"
```

Now requests go through the forward proxy to the target host:

```bash
$ curl http://backend-1:8080/metrics | jq
{
  "name": "backend-1",
  "path": "/metrics",
  "method": "GET",
  "timestamp": "2026-06-29T15:53:38Z",
  "remote_ip": "10.89.9.8:37402",
  "headers": {
    "Accept": [
      "*/*"
    ],
    "Accept-Encoding": [
      "gzip"
    ],
    "Proxy-Connection": [
      "Keep-Alive"
    ],
    "User-Agent": [
      "curl/8.7.1"
    ]
  }
}
```

Notice: `remote_ip` is the **forward proxy's IP**, not the client's. The backend has no idea who the real client is.

---

### Reverse Proxy

Unset the proxy so curl connects directly:

```bash
unset http_proxy
```

Hit the reverse proxy — it round-robins between backends:

```bash
$ curl -s http://localhost:9000/metrics | jq
{
  "name": "backend-1",
  "path": "/metrics",
  "method": "GET",
  "timestamp": "2026-06-29T15:59:10Z",
  "remote_ip": "10.89.9.13:55444",
  "headers": {
    "Accept": [
      "*/*"
    ],
    "Accept-Encoding": [
      "gzip"
    ],
    "User-Agent": [
      "curl/8.7.1"
    ],
    "X-Forwarded-For": [
      "192.168.127.1"
    ]
  }
}
```

Notice: `X-Forwarded-For` is set by the reverse proxy — it passes the original client IP to the backend. The client doesn't know a proxy exists (it just hit `localhost:9000`).
