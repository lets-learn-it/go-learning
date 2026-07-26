# Static (Typed) Client

The **static client** (`kubernetes.Clientset`) is the strongly-typed client-go
interface. Each built-in resource has a Go struct (`*corev1.Pod`,
`*appsv1.Deployment`, ...) and a typed accessor
(`client.CoreV1().Pods(namespace)`), so the compiler checks your field access.

Use it when you work with **well-known, built-in Kubernetes types**. It's the
most ergonomic and safest option — autocompletion, compile-time checks, no
manual field lookups.

## Build the client

```go
config, _ := clientcmd.BuildConfigFromFlags("", kubeconfig) // or rest.InClusterConfig()
client, _ := kubernetes.NewForConfig(config)
```

- `KUBECONFIG` set → uses that kubeconfig (out-of-cluster).
- Otherwise → falls back to `rest.InClusterConfig()` (running inside a Pod).

## What this example does

- List all Pods in a namespace — `client.CoreV1().Pods(ns).List(...)`.
- List Pods filtered by **label** — `ListOptions{LabelSelector: "tier=control-plane"}`.
- List Pods filtered by **field** — `ListOptions{FieldSelector: "status.phase=Running"}`.
- Create a Pod from a typed `corev1.Pod` struct — `client.CoreV1().Pods(ns).Create(...)`.

Because the objects are typed, you read status directly: `pod.Status.Phase`,
`pod.Name`, `pod.Labels`.

## Static vs dynamic

| | Static (typed) | Dynamic |
| --- | --- | --- |
| Types | Compile-time structs | `unstructured.Unstructured` (maps) |
| Best for | Built-in resources | CRDs / unknown/arbitrary types |
| Field access | `pod.Status.Phase` | `unstructured.NestedString(obj, "status", "phase")` |

See [../01-dynamic-client](../01-dynamic-client/) for the untyped counterpart.

## Run

```sh
export KUBECONFIG=~/.kube/config
go run .
```

## References

- [client-go](https://github.com/kubernetes/client-go)
- [client-go examples](https://github.com/kubernetes/client-go/tree/master/examples)
