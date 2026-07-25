# Simple Mutating Webhook

## Create Certs

```sh
openssl req -x509 -sha256 -nodes -days 365 -newkey rsa:2048 -addext "subjectAltName = DNS:mutating-webhook.default.svc" -keyout ca.key -out ca.crt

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
        Port:     8081,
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

The `EndpointSlice` targets your host IP on port `8081`, while the `Service`
(`mutating-webhook.default.svc:443`) keeps the DNS name the TLS cert was issued for.

### 4. Match the webhook path

controller-runtime auto-generates the path as
`/mutate-<group>-<version>-<kind>`. For a **core** `Pod` the group is empty,
so the path is `/mutate--v1-pod` (note the double dash). `manifests/webhook.yaml`
must use this exact path:

```yaml
clientConfig:
  service:
    namespace: default
    name: mutating-webhook
    path: /mutate--v1-pod
    port: 443
```

> A mismatched path produces:
> `failed calling webhook ...: the server could not find the requested resource` (HTTP 404)

### 5. Apply the webhook config and test

```sh
kubectl apply -f manifests/webhook.yaml
kubectl apply -f manifests/pods.yaml
```

Unlike a validating webhook, this webhook **mutates** the incoming pod: the
`Default` method injects the label `owner: PSKP-95`. Verify with:

```sh
kubectl get pod <pod-name> -o jsonpath='{.metadata.labels.owner}'
# -> PSKP-95
```

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `.../serving-certs/tls.crt: no such file or directory` | Default cert dir/filenames not present | Set `CertDir`/`CertName`/`KeyName` in `webhook.Options` |
| `the server could not find the requested resource` (404) | Webhook path mismatch | Use `/mutate--v1-pod` for core Pods |
| TLS verification errors | `caBundle` doesn't match cert / wrong SAN | Regenerate cert with `subjectAltName = DNS:mutating-webhook.default.svc` and update `caBundle` |

## References

[[00] controller-runtime examples - builtins](https://github.com/kubernetes-sigs/controller-runtime/tree/main/examples/builtins)
