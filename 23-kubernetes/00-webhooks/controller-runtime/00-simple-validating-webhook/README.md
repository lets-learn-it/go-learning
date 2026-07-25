# Simple Validating Webhook

## Create Certs

```sh
openssl req -x509 -sha256 -nodes -days 365 -newkey rsa:2048 -addext "subjectAltName = DNS:my-service.default.svc" -keyout ca.key -out ca.crt

# caBundle in webhook.yaml
cat ca.crt | base64 | fold
```

## Running Locally Against a kind Cluster (Podman)

The webhook server runs on your local machine while the kind cluster's API server
calls back into it. Routing is done via a `Service` + `EndpointSlice`.

### 1. Point the webhook server at the cert files

By default controller-runtime looks for `tls.crt` / `tls.key` under
`<temp-dir>/k8s-webhook-server/serving-certs`. Since the repo ships `ca.crt` /
`ca.key` under `manifests/`, the server is configured explicitly in `main.go`:

```go
mgr, err := manager.New(config.GetConfigOrDie(), manager.Options{
    WebhookServer: webhook.NewServer(webhook.Options{
        Port:     8080,
        CertDir:  "manifests",
        CertName: "ca.crt",
        KeyName:  "ca.key",
    }),
})
```

> Without this, startup fails with:
> `open /var/folders/.../k8s-webhook-server/serving-certs/tls.crt: no such file or directory`

### 2. Run the webhook locally

```sh
go run .
```

### 3. Route cluster traffic to your host

Find the host IP reachable from inside the kind node:

```sh
podman ps --format '{{.Names}}'
podman exec -it <kind-control-plane> getent hosts host.containers.internal
```

Put that IP into the `EndpointSlice` address in `manifests/local_test.yaml`, then apply:

```sh
kubectl apply -f manifests/local_test.yaml
```

The `EndpointSlice` targets your host IP on port `8080`, while the `Service`
(`my-service.default.svc:443`) keeps the DNS name the TLS cert was issued for.

### 4. Match the webhook path

controller-runtime auto-generates the path as
`/validate-<group>-<version>-<kind>`. For a **core** `Pod` the group is empty,
so the path is `/validate--v1-pod` (note the double dash). `manifests/webhook.yaml`
must use this exact path:

```yaml
clientConfig:
  service:
    namespace: default
    name: my-service
    path: /validate--v1-pod
    port: 443
```

> A mismatched path produces:
> `failed calling webhook ...: the server could not find the requested resource` (HTTP 404)

### 5. Apply the webhook config and test

```sh
kubectl apply -f manifests/webhook.yaml
kubectl apply -f manifests/pods.yaml
```

A pod without the `owner: PSKP-95` label is rejected with
`label owner with value PSKP-95 not exists.`

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `.../serving-certs/tls.crt: no such file or directory` | Default cert dir/filenames not present | Set `CertDir`/`CertName`/`KeyName` in `webhook.Options` |
| `the server could not find the requested resource` (404) | Webhook path mismatch | Use `/validate--v1-pod` for core Pods |
| TLS verification errors | `caBundle` doesn't match cert / wrong SAN | Regenerate cert with `subjectAltName = DNS:my-service.default.svc` and update `caBundle` |

## References

[[00] controller-runtime examples - builtins](https://github.com/kubernetes-sigs/controller-runtime/tree/main/examples/builtins)
