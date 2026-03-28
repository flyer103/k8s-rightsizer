package recommender

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/flyer103/k8s-rightsizer/pkg/analyzer"
)

type Recommendation struct {
	CurrentCPURequest       string
	CurrentCPULimit         string
	CurrentMemoryRequest    string
	CurrentMemoryLimit      string
	ActualCPUAvg            string
	ActualCPUPeak           string
	ActualMemoryAvg         string
	ActualMemoryPeak        string
	RecommendedCPURequest   string
	RecommendedCPULimit     string
	RecommendedMemoryRequest string
	RecommendedMemoryLimit  string
	CPUSavings              string
	MemorySavings           string
}

type Recommender struct{}

func NewRecommender() *Recommender {
	return &Recommender{}
}

func (r *Recommender) Generate(results map[string]map[string]analyzer.ResourceUsage) map[string]map[string]Recommendation {
	recommendations := make(map[string]map[string]Recommendation)

	for ns, pods := range results {
		recommendations[ns] = make(map[string]Recommendation)
		for podName, usage := range pods {
			rec := r.generateRecommendation(usage)
			recommendations[ns][podName] = rec
		}
	}

	return recommendations
}

func (r *Recommender) generateRecommendation(usage analyzer.ResourceUsage) Recommendation {
	// Parse current values
	currentCPUReq := parseCPU(usage.CPURequest)
	currentMemReq := parseMemory(usage.MemoryRequest)

	// Parse actual usage
	actualCPUAvg := parseCPU(usage.CPUActualAvg)
	actualCPUPeak := parseCPU(usage.CPUActualPeak)
	actualMemAvg := parseMemory(usage.MemoryActualAvg)
	actualMemPeak := parseMemory(usage.MemoryActualPeak)

	// Generate recommendations
	// Strategy: Request = max(avg * 1.5, peak)
	//           Limit = peak * 2
	var recCPUReq, recCPULimit, recMemReq, recMemLimit int64

	if actualCPUAvg > 0 {
		avgWithBuffer := actualCPUAvg * 150 / 100 // 1.5x
		recCPUReq = max(avgWithBuffer, actualCPUPeak)
		recCPULimit = actualCPUPeak * 2
	} else {
		// If no metrics, keep current values
		recCPUReq = currentCPUReq
		recCPULimit = currentCPUReq * 2
	}

	if actualMemAvg > 0 {
		avgWithBuffer := actualMemAvg * 150 / 100
		recMemReq = max(avgWithBuffer, actualMemPeak)
		recMemLimit = actualMemPeak * 2
	} else {
		recMemReq = currentMemReq
		recMemLimit = currentMemReq * 2
	}

	// Calculate savings
	var cpuSavings, memSavings string
	if currentCPUReq > 0 && recCPUReq > 0 {
		savings := (currentCPUReq - recCPUReq) * 100 / currentCPUReq
		cpuSavings = fmt.Sprintf("%d%%", savings)
	}

	if currentMemReq > 0 && recMemReq > 0 {
		savings := (currentMemReq - recMemReq) * 100 / currentMemReq
		memSavings = fmt.Sprintf("%d%%", savings)
	}

	return Recommendation{
		CurrentCPURequest:       usage.CPURequest,
		CurrentCPULimit:         fmt.Sprintf("%dm", currentCPUReq*2),
		CurrentMemoryRequest:    usage.MemoryRequest,
		CurrentMemoryLimit:      fmt.Sprintf("%dMi", currentMemReq*2),
		ActualCPUAvg:            usage.CPUActualAvg,
		ActualCPUPeak:           usage.CPUActualPeak,
		ActualMemoryAvg:         usage.MemoryActualAvg,
		ActualMemoryPeak:        usage.MemoryActualPeak,
		RecommendedCPURequest:   fmt.Sprintf("%dm", recCPUReq),
		RecommendedCPULimit:     fmt.Sprintf("%dm", recCPULimit),
		RecommendedMemoryRequest: fmt.Sprintf("%dMi", recMemReq/1024/1024),
		RecommendedMemoryLimit:  fmt.Sprintf("%dMi", recMemLimit/1024/1024),
		CPUSavings:              cpuSavings,
		MemorySavings:           memSavings,
	}
}

func parseCPU(cpu string) int64 {
	if cpu == "" || cpu == "N/A" {
		return 0
	}

	cpu = strings.TrimSpace(cpu)

	// Handle millicores
	if strings.HasSuffix(cpu, "m") {
		val, err := strconv.ParseInt(strings.TrimSuffix(cpu, "m"), 10, 64)
		if err != nil {
			return 0
		}
		return val
	}

	// Handle full cores
	val, err := strconv.ParseInt(cpu, 10, 64)
	if err != nil {
		return 0
	}
	return val * 1000
}

func parseMemory(mem string) int64 {
	if mem == "" || mem == "N/A" {
		return 0
	}

	mem = strings.TrimSpace(mem)

	// Parse Kubernetes resource format
	var value int64
	var unit string

	if strings.HasSuffix(mem, "Gi") {
		unit = "Gi"
		val, err := strconv.ParseInt(strings.TrimSuffix(mem, "Gi"), 10, 64)
		if err != nil {
			return 0
		}
		value = val * 1024 * 1024 * 1024
	} else if strings.HasSuffix(mem, "Mi") {
		unit = "Mi"
		val, err := strconv.ParseInt(strings.TrimSuffix(mem, "Mi"), 10, 64)
		if err != nil {
			return 0
		}
		value = val * 1024 * 1024
	} else if strings.HasSuffix(mem, "Ki") {
		unit = "Ki"
		val, err := strconv.ParseInt(strings.TrimSuffix(mem, "Ki"), 10, 64)
		if err != nil {
			return 0
		}
		value = val * 1024
	} else {
		// Assume bytes
		val, err := strconv.ParseInt(mem, 10, 64)
		if err != nil {
			return 0
		}
		value = val
	}

	_ = unit // Avoid unused variable error
	return value
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
