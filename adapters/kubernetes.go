package adapters

import (
	"context"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/tools/clientcmd"
)

func FromCluster(ctx context.Context, namespace string) ([]byte, error) {
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(clientcmd.NewDefaultClientConfigLoadingRules(), &clientcmd.ConfigOverrides{}).ClientConfig()
	if err != nil {
		return nil, err
	}
	client, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}
	resource := schema.GroupVersionResource{Version: "v1", Resource: "configmaps"}
	obj, err := client.Resource(resource).Namespace(namespace).Get(ctx, "oficina", metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	data, ok, err := unstructured.NestedString(obj.Object, "data", "labs.json")
	if !ok || err != nil {
		return nil, fmt.Errorf("campo labs.json ausente")
	}
	return []byte(data), nil
}
