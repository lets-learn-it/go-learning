# Leases & Leader Election

A **Lease** (`coordination.k8s.io/v1`) is a lightweight Kubernetes object used as
a distributed lock. It's the primitive behind **leader election**: when several
replicas of a controller/operator run for high availability, only **one** should
act at a time. They compete to hold a Lease, and the holder becomes the leader.

## How it works

- Each instance has a unique **identity** (here a random int).
- All instances try to acquire/renew the same `Lease` object
  (`demo-lease` in `default`).
- The current holder periodically **renews** the lease before it expires.
- If the leader dies and fails to renew within `LeaseDuration`, another instance
  acquires the lease and takes over.

## Key timings

| Field | Meaning |
| --- | --- |
| `LeaseDuration` | How long a non-leader waits before trying to take over (60s) |
| `RenewDeadline` | How long the leader keeps trying to renew before giving up (15s) |
| `RetryPeriod` | How often instances retry acquire/renew actions (5s) |

Constraint: `RenewDeadline` must be shorter than `LeaseDuration`, and
`RetryPeriod` shorter than `RenewDeadline`.

## The lock

```go
lock := &resourcelock.LeaseLock{
    LeaseMeta:  v1.ObjectMeta{Name: "demo-lease", Namespace: "default"},
    Client:     client.CoordinationV1(),
    LockConfig: resourcelock.ResourceLockConfig{Identity: id},
}
```

`LeaseLock` is the modern lock type (older code used ConfigMap/Endpoints locks).

## Callbacks

- `OnStartedLeading(ctx)` — this instance became leader; start doing work here.
  The `ctx` is cancelled when leadership is lost.
- `OnStoppedLeading()` — lost leadership; stop work and clean up.
- `OnNewLeader(identity)` — informational; fires when any instance becomes leader.

`ReleaseOnCancel: true` makes the leader release the lease promptly on shutdown
(SIGINT/SIGTERM here) so a standby can take over without waiting for expiry.

## Try it

Run the same binary in **two terminals** — one becomes leader
(`OnStartedLeading`), the other waits (`OnNewLeader`). Kill the leader (Ctrl+C)
and watch the second take over.

```sh
export KUBECONFIG=~/.kube/config
go run .        # terminal 1
go run .        # terminal 2

# inspect the lease
kubectl get lease demo-lease -n default -o yaml
```

## References

- [Kubernetes docs — Leases](https://kubernetes.io/docs/concepts/architecture/leases/)
- [client-go leaderelection package](https://pkg.go.dev/k8s.io/client-go/tools/leaderelection)
- [client-go leader-election example](https://github.com/kubernetes/client-go/tree/master/examples/leader-election)
