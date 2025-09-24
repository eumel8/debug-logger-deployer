package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

type K8sClient struct {
	clientset     *kubernetes.Clientset
	dynamicClient dynamic.Interface
}

func main() {
	var configFile = flag.String("config", "config.yaml", "Path to configuration file")
	var deleteResources = flag.Bool("delete", false, "Delete resources instead of creating them")
	var kubeconfig = flag.String("kubeconfig", "", "Path to kubeconfig file")
	flag.Parse()

	if *kubeconfig == "" {
		if home := homedir.HomeDir(); home != "" {
			*kubeconfig = filepath.Join(home, ".kube", "config")
		}
	}

	config, err := LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	k8sClient, err := newK8sClient(*kubeconfig)
	if err != nil {
		log.Fatalf("Error creating Kubernetes client: %v", err)
	}

	if *deleteResources {
		err = k8sClient.deleteResources(config)
		if err != nil {
			log.Fatalf("Error deleting resources: %v", err)
		}
		fmt.Println("Resources deleted successfully")
	} else {
		err = k8sClient.createResources(config)
		if err != nil {
			log.Fatalf("Error creating resources: %v", err)
		}
		fmt.Println("Resources created successfully")
	}
}

func newK8sClient(kubeconfigPath string) (*K8sClient, error) {
	var config *rest.Config
	var err error

	// Check for KUBECONFIG environment variable first
	kubeconfigEnv := os.Getenv("KUBECONFIG")
	if kubeconfigEnv != "" {
		kubeconfigPath = kubeconfigEnv
	}

	// Try to load kubeconfig
	config, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create config from kubeconfig at %s: %v", kubeconfigPath, err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %v", err)
	}

	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %v", err)
	}

	return &K8sClient{
		clientset:     clientset,
		dynamicClient: dynamicClient,
	}, nil
}

func (k *K8sClient) createResources(config *Config) error {
	ctx := context.Background()

	fmt.Printf("Creating Service: %s in namespace %s\n", config.Metadata.Name, config.Metadata.Namespace)
	service := createService(config)
	_, err := k.clientset.CoreV1().Services(config.Metadata.Namespace).Create(ctx, service, metav1.CreateOptions{})
	if err != nil && !errors.IsAlreadyExists(err) {
		return fmt.Errorf("failed to create service: %v", err)
	}

	fmt.Printf("Creating Deployment: %s in namespace %s\n", config.Metadata.Name, config.Metadata.Namespace)
	deployment := createDeployment(config)
	_, err = k.clientset.AppsV1().Deployments(config.Metadata.Namespace).Create(ctx, deployment, metav1.CreateOptions{})
	if err != nil && !errors.IsAlreadyExists(err) {
		return fmt.Errorf("failed to create deployment: %v", err)
	}

	fmt.Printf("Creating ClusterOutput: debug in namespace %s\n", config.Metadata.Namespace)
	clusterOutput := createClusterOutput(config)
	_, err = k.dynamicClient.Resource(getClusterOutputGVR()).Namespace(config.Metadata.Namespace).Create(ctx, clusterOutput, metav1.CreateOptions{})
	if err != nil && !errors.IsAlreadyExists(err) {
		return fmt.Errorf("failed to create clusteroutput: %v", err)
	}

	fmt.Printf("Creating ClusterFlow: debug in namespace %s\n", config.Metadata.Namespace)
	clusterFlow := createClusterFlow(config)
	_, err = k.dynamicClient.Resource(getClusterFlowGVR()).Namespace(config.Metadata.Namespace).Create(ctx, clusterFlow, metav1.CreateOptions{})
	if err != nil && !errors.IsAlreadyExists(err) {
		return fmt.Errorf("failed to create clusterflow: %v", err)
	}

	return nil
}

func (k *K8sClient) deleteResources(config *Config) error {
	ctx := context.Background()

	fmt.Printf("Deleting ClusterFlow: debug from namespace %s\n", config.Metadata.Namespace)
	err := k.dynamicClient.Resource(getClusterFlowGVR()).Namespace(config.Metadata.Namespace).Delete(ctx, "debug", metav1.DeleteOptions{})
	if err != nil && !errors.IsNotFound(err) {
		return fmt.Errorf("failed to delete clusterflow: %v", err)
	}

	fmt.Printf("Deleting ClusterOutput: debug from namespace %s\n", config.Metadata.Namespace)
	err = k.dynamicClient.Resource(getClusterOutputGVR()).Namespace(config.Metadata.Namespace).Delete(ctx, "debug", metav1.DeleteOptions{})
	if err != nil && !errors.IsNotFound(err) {
		return fmt.Errorf("failed to delete clusteroutput: %v", err)
	}

	fmt.Printf("Deleting Deployment: %s from namespace %s\n", config.Metadata.Name, config.Metadata.Namespace)
	err = k.clientset.AppsV1().Deployments(config.Metadata.Namespace).Delete(ctx, config.Metadata.Name, metav1.DeleteOptions{})
	if err != nil && !errors.IsNotFound(err) {
		return fmt.Errorf("failed to delete deployment: %v", err)
	}

	fmt.Printf("Deleting Service: %s from namespace %s\n", config.Metadata.Name, config.Metadata.Namespace)
	err = k.clientset.CoreV1().Services(config.Metadata.Namespace).Delete(ctx, config.Metadata.Name, metav1.DeleteOptions{})
	if err != nil && !errors.IsNotFound(err) {
		return fmt.Errorf("failed to delete service: %v", err)
	}

	return nil
}