package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	podGVR = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}
)

func main() {
	kubeconfig := strings.TrimSpace(os.Getenv("KUBECONFIG"))
	var kconfig *rest.Config = nil

	if kubeconfig != "" {
		config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			log.Printf("Error while reading kubeconfig, %s", err.Error())
		}
		kconfig = config
	} else {
		config, err := rest.InClusterConfig()
		if err != nil {
			panic(err.Error())
		}
		kconfig = config
	}

	client, err := dynamic.NewForConfig(kconfig)
	if err != nil {
		panic(err.Error())
	}

	// list all pods from kube-system namespace
	ListAllPodsFromNamespace(client, "kube-system")

	// list all pods from kube-system namespace with label tier=control-plane
	ListAllPodsFromNamespaceWithLabel(client, "kube-system", "tier=control-plane")

	// list all pods which have priority more than 0
	ListAllPodsFromNamespaceWithField(client, "kube-system", "status.phase=Running")

	// create new pod
	CreatePodInNamespace(client, "kube-system", "nginx:stable-alpine")
}

func ListAllPodsFromNamespace(client *dynamic.DynamicClient, namespace string) {
	fmt.Printf("Listing all pods from %s namespace\n", namespace)
	podList, err := client.Resource(podGVR).Namespace(namespace).List(context.TODO(), v1.ListOptions{})
	if err != nil {
		panic(err.Error())
	}

	for i, pod := range podList.Items {
		phase, _, _ := unstructured.NestedString(pod.Object, "status", "phase")
		fmt.Printf("%d: %s, %s\n", i, pod.GetName(), phase)
	}
}

func ListAllPodsFromNamespaceWithLabel(client *dynamic.DynamicClient, namespace string, label string) {
	fmt.Printf("Listing all pods from %s namespace with label %s\n", namespace, label)
	podList, err := client.Resource(podGVR).Namespace(namespace).List(context.TODO(), v1.ListOptions{LabelSelector: label})
	if err != nil {
		panic(err.Error())
	}

	for i, pod := range podList.Items {
		fmt.Printf("%d: %s, %v\n", i, pod.GetName(), pod.GetLabels())
	}
}

func ListAllPodsFromNamespaceWithField(client *dynamic.DynamicClient, namespace string, field string) {
	fmt.Printf("Listing all pods from %s namespace with field %s\n", namespace, field)
	podList, err := client.Resource(podGVR).Namespace(namespace).List(context.TODO(), v1.ListOptions{FieldSelector: field})
	if err != nil {
		panic(err.Error())
	}

	for i, pod := range podList.Items {
		phase, _, _ := unstructured.NestedString(pod.Object, "status", "phase")
		fmt.Printf("%d: %s, %s\n", i, pod.GetName(), phase)
	}
}

func CreatePodInNamespace(client *dynamic.DynamicClient, namespace string, image string) {
	pod := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Pod",
			"metadata": map[string]interface{}{
				"name": "demo-pod",
			},
			"spec": map[string]interface{}{
				"containers": []interface{}{
					map[string]interface{}{
						"name":  "nginx",
						"image": image,
						"env": []interface{}{
							map[string]interface{}{
								"name":  "demo",
								"value": "Yes",
							},
						},
					},
				},
			},
		},
	}

	fmt.Printf("Creating pod in %s namespace with image %s\n", namespace, image)
	newPod, err := client.Resource(podGVR).Namespace(namespace).Create(context.TODO(), pod, v1.CreateOptions{})
	if err != nil {
		panic(err.Error())
	}

	fmt.Printf("New Pod: %s", newPod.GetName())
}
