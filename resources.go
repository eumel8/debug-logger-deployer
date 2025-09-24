package main

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func createService(config *Config) *corev1.Service {
	return &corev1.Service{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "Service",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.Metadata.Name,
			Namespace: config.Metadata.Namespace,
		},
		Spec: corev1.ServiceSpec{
			Type: corev1.ServiceTypeClusterIP,
			Ports: []corev1.ServicePort{
				{
					Port:       config.Service.Port,
					TargetPort: intstr.FromString(config.Service.TargetPort),
					Protocol:   corev1.ProtocolTCP,
					Name:       config.Service.TargetPort,
				},
			},
			Selector: map[string]string{
				"app.kubernetes.io/name": config.Metadata.Name,
			},
		},
	}
}

func createDeployment(config *Config) *appsv1.Deployment {
	replicas := int32(1)
	user := int64(1000)
	group := int64(1000)
	
	return &appsv1.Deployment{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.Metadata.Name,
			Namespace: config.Metadata.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app.kubernetes.io/name": config.Metadata.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app.kubernetes.io/name": config.Metadata.Name,
					},
					Annotations: map[string]string{
						"fluentbit.io/exclude": "true",
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "fluentbit",
							Image: config.Deployment.Image,
							Args:  config.Deployment.Args,
							Ports: []corev1.ContainerPort{
								{
									Name:          config.Service.TargetPort,
									ContainerPort: config.Service.Port,
								},
							},
							SecurityContext: &corev1.SecurityContext{
								AllowPrivilegeEscalation: &[]bool{false}[0],
								Capabilities: &corev1.Capabilities{
									Drop: []corev1.Capability{"ALL"},
								},
								Privileged:             &[]bool{false}[0],
								ReadOnlyRootFilesystem: &[]bool{true}[0],
								RunAsUser:              &user,
								RunAsGroup:             &group,
							},
						},
					},
					SecurityContext: &corev1.PodSecurityContext{
						FSGroup:            &group,
						RunAsNonRoot:       &[]bool{true}[0],
						SupplementalGroups: []int64{1000},
					},
				},
			},
		},
	}
}

func createClusterOutput(config *Config) *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterOutput",
			"metadata": map[string]interface{}{
				"name":      "debug",
				"namespace": config.Metadata.Namespace,
			},
			"spec": map[string]interface{}{
				"http": map[string]interface{}{
					"endpoint":     config.ClusterOutput.Endpoint,
					"content_type": "application/json",
					"buffer": map[string]interface{}{
						"type":                "memory",
						"flush_interval":      "1s",
						"retry_max_interval":  "30s",
						"retry_forever":       true,
						"flush_thread_count":  2,
					},
				},
			},
		},
	}
}

func createClusterFlow(config *Config) *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "logging.banzaicloud.io/v1beta1",
			"kind":       "ClusterFlow",
			"metadata": map[string]interface{}{
				"name":      "debug",
				"namespace": config.Metadata.Namespace,
			},
			"spec": map[string]interface{}{
				"globalOutputRefs": []string{"debug"},
				"match": []map[string]interface{}{
					{
						"select": map[string]interface{}{
							"namespaces": config.ClusterFlow.Namespaces,
						},
					},
				},
			},
		},
	}
}

func getClusterOutputGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{
		Group:    "logging.banzaicloud.io",
		Version:  "v1beta1",
		Resource: "clusteroutputs",
	}
}

func getClusterFlowGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{
		Group:    "logging.banzaicloud.io",
		Version:  "v1beta1",
		Resource: "clusterflows",
	}
}