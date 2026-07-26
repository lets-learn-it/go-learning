# Dynamic Client

The **dynamic client** (`dynamic.DynamicClient`) is an untyped client-go
interface. Instead of Go structs it works with
`unstructured.Unstructured` — objects backed by
`map[string]interface{}`. You address any resource by its
**GroupVersionResource (GVR)** rather than a typed accessor.

Use it when the type isn't known at compile time: **CRDs**, generic controllers,
tooling that operates over arbitrary resources, or code that must handle many
kinds uniformly.

## GroupVersionResource

```go
var podGVR = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}
```

- `Resource` is the **lowercase plural** name (`pods`, `deployments`), not the Kind.
- Core resources have an empty `Group` (`""`).

## Build the client

```go
config, _ := clientcmd.BuildConfigFromFlags("", kubeconfig) // or rest.InClusterConfig()
client, _ := dynamic.NewForConfig(config)
```

## What this example does

- List all Pods in a namespace — `client.Resource(podGVR).Namespace(ns).List(...)`.
- List Pods filtered by **label** — `ListOptions{LabelSelector: ...}`.
- List Pods filtered by **field** — `ListOptions{FieldSelector: ...}`.
- Create a Pod built **directly as `unstructured.Unstructured`** (nested maps).

## Reading fields (no typed structs)

Since items are `unstructured.Unstructured`, use the `unstructured` helpers
instead of struct fields:

```go
phase, found, err := unstructured.NestedString(pod.Object, "status", "phase")
name := pod.GetName()
labels := pod.GetLabels()
```

Other helpers: `NestedSlice`, `NestedMap`, `NestedInt64`, `NestedStringSlice`.

## Static vs dynamic

| | Static (typed) | Dynamic |
| --- | --- | --- |
| Types | Compile-time structs | `unstructured.Unstructured` (maps) |
| Best for | Built-in resources | CRDs / unknown/arbitrary types |
| Field access | `pod.Status.Phase` | `unstructured.NestedString(obj, "status", "phase")` |

See [../00-static-client](../00-static-client/) for the typed counterpart.

## Run

```sh
export KUBECONFIG=~/.kube/config
go run .
```

## References

- [client-go — dynamic client](https://github.com/kubernetes/client-go/tree/master/dynamic)
- [unstructured helpers](https://pkg.go.dev/k8s.io/apimachinery/pkg/apis/meta/v1/unstructured)
