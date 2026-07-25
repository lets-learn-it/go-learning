# Admission Webhooks

Admission webhooks are HTTP callbacks that intercept requests to the Kubernetes
API server **after** authentication/authorization but **before** an object is
persisted to etcd. They let you enforce policy and mutate objects without
changing the API server itself.

## Types

- **Validating webhook** — inspects an object and either *allows* or *rejects*
  the request. It cannot change the object. Use it for policy enforcement
  (e.g. "every Pod must have an `owner` label").
- **Mutating webhook** — can modify the incoming object by returning a JSON
  patch (e.g. inject a sidecar, add default labels/annotations). Runs *before*
  validating webhooks.

## Admission flow

```
request → authentication → authorization → mutating admission
        → object schema validation → validating admission → persisted to etcd
```

Within admission, mutating webhooks run first, then the object is re-validated
against its schema, then validating webhooks run.

## Key concepts

- **`MutatingWebhookConfiguration` / `ValidatingWebhookConfiguration`** — cluster
  resources that tell the API server *which* requests to send *where*
  (`rules`: apiGroups/versions/resources/operations).
- **`clientConfig`** — how the API server reaches the webhook: either a `url`
  (external) or a `service` reference (in-cluster). The `caBundle` is used to
  verify the webhook server's TLS certificate.
- **TLS is mandatory** — the API server only talks to webhooks over HTTPS, so the
  serving cert's SAN must match the Service DNS name
  (`<service>.<namespace>.svc`).
- **`failurePolicy`** — `Fail` (default) blocks the request if the webhook is
  unreachable; `Ignore` lets it through. Critical for cluster stability.
- **`sideEffects`** and **`admissionReviewVersions`** — required fields declaring
  whether the webhook has side effects and which `AdmissionReview` versions it
  understands.
- **Idempotency** — mutating webhooks may be called more than once for the same
  object, so patches must be idempotent.

## Ways to build them

- **From scratch** — implement the `AdmissionReview` request/response contract
  over plain HTTP. Most explicit; good for understanding the protocol.
- **controller-runtime** — provides a webhook server, handler registration, and
  auto-generated paths (`/validate-<group>-<version>-<kind>`,
  `/mutate-<group>-<version>-<kind>`). Far less boilerplate.
- **kubebuilder / Operator SDK** — scaffold webhook servers, certificates
  (via cert-manager), and manifests on top of controller-runtime.

## References

- [Kubernetes docs — Dynamic Admission Control](https://kubernetes.io/docs/reference/access-authn-authz/extensible-admission-controllers/)
- [Kubernetes docs — Admission Controllers Reference](https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers/)
- [controller-runtime — webhook builder examples](https://github.com/kubernetes-sigs/controller-runtime/tree/main/examples/builtins)
- [kubebuilder book — Webhooks](https://book.kubebuilder.io/reference/webhook-overview.html)
