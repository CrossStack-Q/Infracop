package tools

import (
	"context"
	"io/ioutil"

	"encoding/json"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type K8sExecutor struct {
	Client *kubernetes.Clientset
}

func NewK8sExecutor(kubeconfigPath string) (*K8sExecutor, error) {
	b, err := ioutil.ReadFile(kubeconfigPath)
	if err != nil {
		return nil, err
	}
	cfg, err := clientcmd.RESTConfigFromKubeConfig(b)
	if err != nil {
		return nil, err
	}
	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &K8sExecutor{Client: clientset}, nil
}

func (k *K8sExecutor) ExecuteStep(ctx context.Context, step Step) (StepResult, error) {
	switch step.Type {
	case "k8s.pods":
		ns := step.Args["namespace"].(string)
		pods, err := k.Client.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			return StepResult{Ok: false, Error: err.Error()}, nil
		}
		b, _ := json.Marshal(pods)
		return StepResult{Ok: true, Output: b}, nil
	}
	return StepResult{Ok: false, Error: "unknown k8s step"}, nil
}
