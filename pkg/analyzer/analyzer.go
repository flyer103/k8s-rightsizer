package analyzer

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	metricsv "k8s.io/metrics/pkg/client/clientset/versioned"
)

type ResourceUsage struct {
	CPURequest       string
	CPUActualAvg     string
	CPUActualPeak    string
	MemoryRequest    string
	MemoryActualAvg  string
	MemoryActualPeak string
}

type Analyzer struct {
	clientset     *kubernetes.Clientset
	metricsClient *metricsv.Clientset
	namespace     string
}

func NewAnalyzer(namespace string) (*Analyzer, error) {
	config, err := clientcmd.BuildConfigFromFlags("", "")
	if err != nil {
		return nil, fmt.Errorf("failed to build kubeconfig: %v", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %v", err)
	}

	metricsClient, err := metricsv.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create metrics client: %v", err)
	}

	return &Analyzer{
		clientset:     clientset,
		metricsClient: metricsClient,
		namespace:     namespace,
	}, nil
}

func (a *Analyzer) Analyze(days int) (map[string]map[string]ResourceUsage, error) {
	ctx := context.Background()

	// Get all pods in the namespace
	pods, err := a.clientset.CoreV1().Pods(a.namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %v", err)
	}

	results := make(map[string]map[string]ResourceUsage)

	for _, pod := range pods.Items {
		if results[pod.Namespace] == nil {
			results[pod.Namespace] = make(map[string]ResourceUsage)
		}

		// Get resource requests
		var cpuRequest, memoryRequest string
		for _, container := range pod.Spec.Containers {
			if container.Resources.Requests != nil {
				if cpu, ok := container.Resources.Requests[corev1.ResourceCPU]; ok {
					cpuRequest = cpu.String()
				}
				if mem, ok := container.Resources.Requests[corev1.ResourceMemory]; ok {
					memoryRequest = mem.String()
				}
			}
		}

		// Get actual usage from metrics-server
		// Note: This is a simplified version. In production, you'd query Prometheus
		// for historical data over the specified number of days
		podMetrics, err := a.metricsClient.MetricsV1beta1().PodMetricses(pod.Namespace).Get(ctx, pod.Name, metav1.GetOptions{})
		if err != nil {
			// If metrics not available, use placeholder
			results[pod.Namespace][pod.Name] = ResourceUsage{
				CPURequest:       cpuRequest,
				CPUActualAvg:     "N/A",
				CPUActualPeak:    "N/A",
				MemoryRequest:    memoryRequest,
				MemoryActualAvg:  "N/A",
				MemoryActualPeak: "N/A",
			}
			continue
		}

		// Calculate actual usage
		var totalCPU, totalMemory int64
		for _, container := range podMetrics.Containers {
			totalCPU += container.Usage.Cpu().MilliValue()
			totalMemory += container.Usage.Memory().Value()
		}

		// In production, you'd aggregate historical data here
		// For now, using current metrics as both avg and peak
		results[pod.Namespace][pod.Name] = ResourceUsage{
			CPURequest:       cpuRequest,
			CPUActualAvg:     fmt.Sprintf("%dm", totalCPU),
			CPUActualPeak:    fmt.Sprintf("%dm", totalCPU),
			MemoryRequest:    memoryRequest,
			MemoryActualAvg:  formatMemory(totalMemory),
			MemoryActualPeak: formatMemory(totalMemory),
		}
	}

	return results, nil
}

func formatMemory(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1fGi", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.1fMi", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.1fKi", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%dB", bytes)
	}
}
