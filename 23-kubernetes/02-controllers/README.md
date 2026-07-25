# Controllers & Operators

A **controller** is a control loop that watches the desired state of a resource
and continuously works to make the actual cluster state match it. This
"reconcile toward desired state" model is the heart of how Kubernetes operates.

An **operator** is a controller that encodes *domain-specific operational
knowledge* about an application, usually paired with a
**CustomResourceDefinition (CRD)** so users can manage that app declaratively
with `kubectl`.

## The reconcile loop

```
watch → event (add/update/delete) → enqueue key → Reconcile(key)
      → read desired (spec) + actual state → make them match → update status
```

Reconcilers should be:

- **Level-based, not edge-based** — react to the *current* observed state, not to
  the specific event that triggered the run. Never assume you saw every event.
- **Idempotent** — running `Reconcile` twice with no change must be a no-op.
- **Eventually consistent** — return an error or `RequeueAfter` to retry; the
  loop keeps running until desired == actual.

## Key concepts

- **Custom Resource (CR) + CRD** — extend the API with your own kind
  (`spec` = desired state, `status` = observed state).
- **Informer / cache** — watches the API server and maintains a local cache, so
  reads are cheap and you get change notifications.
- **Work queue** — decouples event delivery from processing; provides rate
  limiting and automatic retries with backoff.
- **Owner references** — link child objects (Deployments, Pods, ConfigMaps) to
  the CR so garbage collection cleans them up automatically.
- **Finalizers** — hook into deletion to run cleanup before the object is
  actually removed.
- **Status & conditions** — report observed state back to users; the API server
  is the source of truth, so avoid caching desired state locally.
- **RBAC** — the controller needs permissions to watch/update the resources it
  manages.

## Ways to build them

- **client-go + informers** — the low-level building blocks (`SharedInformer`,
  `workqueue`). Maximum control, most boilerplate.
- **controller-runtime** — the library behind kubebuilder: manager, caches,
  clients, and a `Reconciler` interface. Handles wiring so you focus on
  reconcile logic.
- **kubebuilder / Operator SDK** — scaffolding tools that generate the CRD,
  API types, controller skeleton, RBAC, and manifests on top of
  controller-runtime.

## References

- [Kubernetes docs — Controllers](https://kubernetes.io/docs/concepts/architecture/controller/)
- [Kubernetes docs — Operator pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
- [sample-controller (client-go)](https://github.com/kubernetes/sample-controller)
- [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime)
- [The Kubebuilder Book](https://book.kubebuilder.io/)
