package generator

import (
	"context"
	"fmt"
	"strings"

	"github.com/flyer103/k8s-rightsizer/pkg/recommender"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/yaml"
)

type Generator struct {
	clientset *kubernetes.Clientset
}

func NewGenerator() *Generator {
	config, err := clientcmd.BuildConfigFromFlags("", "")
	if err != nil {
		panic(err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err)
	}

	return &Generator{
		clientset: clientset,
	}
}

func (g *Generator) GenerateYAML(recommendations map[string]map[string]recommender.Recommendation, namespace string) (string, error) {
	ctx := context.Background()

	// Get all deployments in the namespace
	deployments, err := g.clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list deployments: %v", err)
	}

	var yamlOutputs []string

	for _, deploy := range deployments.Items {
		// Find matching recommendation
		var matchingRec *recommender.Recommendation
		for podName, rec := range recommendations[namespace] {
			if strings.HasPrefix(podName, deploy.Name) {
				matchingRec = &rec
				break
			}
		}

		if matchingRec == nil {
			continue
		}

		// Update container resources
		updatedDeploy := deploy.DeepCopy()
		for i := range updatedDeploy.Spec.Template.Spec.Containers {
			container := &updatedDeploy.Spec.Template.Spec.Containers[i]

			// Parse recommended values
			cpuReq, _ := resource.ParseQuantity(matchingRec.RecommendedCPURequest)
			cpuLimit, _ := resource.ParseQuantity(matchingRec.RecommendedCPULimit)
			memReq, _ := resource.ParseQuantity(matchingRec.RecommendedMemoryRequest)
			memLimit, _ := resource.ParseQuantity(matchingRec.RecommendedMemoryLimit)

			// Update resources
			if container.Resources.Requests == nil {
				container.Resources.Requests = make(corev1.ResourceList)
			}
			container.Resources.Requests[corev1.ResourceCPU] = cpuReq
			container.Resources.Requests[corev1.ResourceMemory] = memReq

			if container.Resources.Limits == nil {
				container.Resources.Limits = make(corev1.ResourceList)
			}
			container.Resources.Limits[corev1.ResourceCPU] = cpuLimit
			container.Resources.Limits[corev1.ResourceMemory] = memLimit
		}

		// Generate YAML
		deployYAML, err := yaml.Marshal(updatedDeploy)
		if err != nil {
			return "", fmt.Errorf("failed to marshal deployment: %v", err)
		}

		yamlOutputs = append(yamlOutputs, string(deployYAML))
	}

	return strings.Join(yamlOutputs, "\n---\n"), nil
}

func (g *Generator) DryRun(recommendations map[string]map[string]recommender.Recommendation, namespace string) error {
	yaml, err := g.GenerateYAML(recommendations, namespace)
	if err != nil {
		return err
	}

	fmt.Println("Dry-run output:")
	fmt.Println(yaml)
	fmt.Println("\nNo changes were applied to the cluster.")

	return nil
}

func (g *Generator) Apply(recommendations map[string]map[string]recommender.Recommendation, namespace string) error {
	ctx := context.Background()

	// Get all deployments
	deployments, err := g.clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list deployments: %v", err)
	}

	for _, deploy := range deployments.Items {
		// Find matching recommendation
		var matchingRec *recommender.Recommendation
		for podName, rec := range recommendations[namespace] {
			if strings.HasPrefix(podName, deploy.Name) {
				matchingRec = &rec
				break
			}
		}

		if matchingRec == nil {
			continue
		}

		// Update container resources
		updatedDeploy := deploy.DeepCopy()
		for i := range updatedDeploy.Spec.Template.Spec.Containers {
			container := &updatedDeploy.Spec.Template.Spec.Containers[i]

			// Parse recommended values
			cpuReq, _ := resource.ParseQuantity(matchingRec.RecommendedCPURequest)
			cpuLimit, _ := resource.ParseQuantity(matchingRec.RecommendedCPULimit)
			memReq, _ := resource.ParseQuantity(matchingRec.RecommendedMemoryRequest)
			memLimit, _ := resource.ParseQuantity(matchingRec.RecommendedMemoryLimit)

			// Update resources
			if container.Resources.Requests == nil {
				container.Resources.Requests = make(corev1.ResourceList)
			}
			container.Resources.Requests[corev1.ResourceCPU] = cpuReq
			container.Resources.Requests[corev1.ResourceMemory] = memReq

			if container.Resources.Limits == nil {
				container.Resources.Limits = make(corev1.ResourceList)
			}
			container.Resources.Limits[corev1.ResourceCPU] = cpuLimit
			container.Resources.Limits[corev1.ResourceMemory] = memLimit
		}

		// Update deployment
		_, err := g.clientset.AppsV1().Deployments(namespace).Update(ctx, updatedDeploy, metav1.UpdateOptions{})
		if err != nil {
			return fmt.Errorf("failed to update deployment %s: %v", deploy.Name, err)
		}

		fmt.Printf("✅ Updated deployment: %s\n", deploy.Name)
	}

	return nil
}

func (g *Generator) GenerateMarkdown(recommendations map[string]map[string]recommender.Recommendation, namespace string) string {
	var md strings.Builder

	md.WriteString("# K8s Resource Optimization Report\n\n")
	md.WriteString(fmt.Sprintf("**Namespace:** %s\n\n", namespace))
	md.WriteString("## Recommendations\n\n")

	for ns, pods := range recommendations {
		md.WriteString(fmt.Sprintf("### Namespace: %s\n\n", ns))
		for podName, rec := range pods {
			md.WriteString(fmt.Sprintf("#### Pod: %s\n\n", podName))
			md.WriteString("| Resource | Current | Actual Avg | Actual Peak | Recommended | Savings |\n")
			md.WriteString("|----------|---------|------------|-------------|-------------|----------|\n")
			md.WriteString(fmt.Sprintf("| CPU | %s | %s | %s | %s | %s |\n",
				rec.CurrentCPURequest, rec.ActualCPUAvg, rec.ActualCPUPeak,
				rec.RecommendedCPURequest, rec.CPUSavings))
			md.WriteString(fmt.Sprintf("| Memory | %s | %s | %s | %s | %s |\n\n",
				rec.CurrentMemoryRequest, rec.ActualMemoryAvg, rec.ActualMemoryPeak,
				rec.RecommendedMemoryRequest, rec.MemorySavings))
		}
	}

	return md.String()
}
