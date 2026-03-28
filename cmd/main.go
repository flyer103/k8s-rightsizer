package main

import (
	"fmt"
	"os"

	"github.com/flyer103/k8s-rightsizer/pkg/analyzer"
	"github.com/flyer103/k8s-rightsizer/pkg/generator"
	"github.com/flyer103/k8s-rightsizer/pkg/recommender"
	"github.com/spf13/cobra"
)

var (
	namespace string
	days      int
	output    string
	dryRun    bool
)

var rootCmd = &cobra.Command{
	Use:   "k8s-rightsizer",
	Short: "K8s Resource Right-sizer - Optimize your Kubernetes resource requests",
	Long: `Automatically analyze and optimize Kubernetes resource requests and limits
to reduce cloud costs by 20-40%.

Examples:
  # Analyze resource usage for the last 7 days
  k8s-rightsizer analyze --namespace=production --days=7

  # Generate optimization recommendations
  k8s-rightsizer recommend --namespace=production

  # Generate optimized YAML
  k8s-rightsizer generate --namespace=production --output=optimized.yaml

  # Preview changes (dry-run)
  k8s-rightsizer apply --namespace=production --dry-run`,
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze resource usage in the cluster",
	RunE: func(cmd *cobra.Command, args []string) error {
		a, err := analyzer.NewAnalyzer(namespace)
		if err != nil {
			return fmt.Errorf("failed to create analyzer: %v", err)
		}

		results, err := a.Analyze(days)
		if err != nil {
			return fmt.Errorf("failed to analyze: %v", err)
		}

		// Print results
		fmt.Println("\n📊 Resource Usage Analysis")
		fmt.Println("==========================")
		for ns, pods := range results {
			fmt.Printf("\nNamespace: %s\n", ns)
			for podName, usage := range pods {
				fmt.Printf("  Pod: %s\n", podName)
				fmt.Printf("    CPU: Request=%s, Actual Avg=%s, Peak=%s\n",
					usage.CPURequest, usage.CPUActualAvg, usage.CPUActualPeak)
				fmt.Printf("    Memory: Request=%s, Actual Avg=%s, Peak=%s\n",
					usage.MemoryRequest, usage.MemoryActualAvg, usage.MemoryActualPeak)
			}
		}

		return nil
	},
}

var recommendCmd = &cobra.Command{
	Use:   "recommend",
	Short: "Generate optimization recommendations",
	RunE: func(cmd *cobra.Command, args []string) error {
		a, err := analyzer.NewAnalyzer(namespace)
		if err != nil {
			return fmt.Errorf("failed to create analyzer: %v", err)
		}

		results, err := a.Analyze(days)
		if err != nil {
			return fmt.Errorf("failed to analyze: %v", err)
		}

		r := recommender.NewRecommender()
		recommendations := r.Generate(results)

		// Print recommendations
		fmt.Println("\n💡 Optimization Recommendations")
		fmt.Println("================================")
		for ns, pods := range recommendations {
			fmt.Printf("\nNamespace: %s\n", ns)
			for podName, rec := range pods {
				fmt.Printf("  Pod: %s\n", podName)
				fmt.Printf("    Current: Request %s/%s, Limit %s/%s\n",
					rec.CurrentCPURequest, rec.CurrentMemoryRequest,
					rec.CurrentCPULimit, rec.CurrentMemoryLimit)
				fmt.Printf("    Actual:  Avg %s/%s, Peak %s/%s\n",
					rec.ActualCPUAvg, rec.ActualMemoryAvg,
					rec.ActualCPUPeak, rec.ActualMemoryPeak)
				fmt.Printf("    Recommendation: Request %s/%s, Limit %s/%s\n",
					rec.RecommendedCPURequest, rec.RecommendedMemoryRequest,
					rec.RecommendedCPULimit, rec.RecommendedMemoryLimit)
				fmt.Printf("    Savings: %s CPU, %s Memory\n",
					rec.CPUSavings, rec.MemorySavings)
			}
		}

		return nil
	},
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate optimized YAML manifests",
	RunE: func(cmd *cobra.Command, args []string) error {
		a, err := analyzer.NewAnalyzer(namespace)
		if err != nil {
			return fmt.Errorf("failed to create analyzer: %v", err)
		}

		results, err := a.Analyze(days)
		if err != nil {
			return fmt.Errorf("failed to analyze: %v", err)
		}

		r := recommender.NewRecommender()
		recommendations := r.Generate(results)

		g := generator.NewGenerator()
		yaml, err := g.GenerateYAML(recommendations, namespace)
		if err != nil {
			return fmt.Errorf("failed to generate YAML: %v", err)
		}

		if output != "" {
			err = os.WriteFile(output, []byte(yaml), 0644)
			if err != nil {
				return fmt.Errorf("failed to write file: %v", err)
			}
			fmt.Printf("✅ Optimized YAML written to %s\n", output)
		} else {
			fmt.Println(yaml)
		}

		return nil
	},
}

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply optimized resources to the cluster",
	RunE: func(cmd *cobra.Command, args []string) error {
		if dryRun {
			fmt.Println("🔍 Dry-run mode: showing changes without applying")
		}

		a, err := analyzer.NewAnalyzer(namespace)
		if err != nil {
			return fmt.Errorf("failed to create analyzer: %v", err)
		}

		results, err := a.Analyze(days)
		if err != nil {
			return fmt.Errorf("failed to analyze: %v", err)
		}

		r := recommender.NewRecommender()
		recommendations := r.Generate(results)

		g := generator.NewGenerator()

		if dryRun {
			err = g.DryRun(recommendations, namespace)
			if err != nil {
				return fmt.Errorf("dry-run failed: %v", err)
			}
		} else {
			err = g.Apply(recommendations, namespace)
			if err != nil {
				return fmt.Errorf("failed to apply: %v", err)
			}
			fmt.Println("✅ Resources optimized successfully")
		}

		return nil
	},
}

func init() {
	analyzeCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Namespace to analyze")
	analyzeCmd.Flags().IntVarP(&days, "days", "d", 7, "Number of days to analyze")

	recommendCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Namespace to analyze")
	recommendCmd.Flags().IntVarP(&days, "days", "d", 7, "Number of days to analyze")

	generateCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Namespace to generate")
	generateCmd.Flags().StringVarP(&output, "output", "o", "", "Output file path")
	generateCmd.Flags().IntVarP(&days, "days", "d", 7, "Number of days to analyze")

	applyCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Namespace to apply")
	applyCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Dry-run mode")
	applyCmd.Flags().IntVarP(&days, "days", "d", 7, "Number of days to analyze")

	rootCmd.AddCommand(analyzeCmd)
	rootCmd.AddCommand(recommendCmd)
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(applyCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
