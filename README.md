# K8s Resource Right-sizer

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/flyer103/k8s-rightsizer)](https://goreportcard.com/report/github.com/flyer103/k8s-rightsizer)

Automatically optimize Kubernetes resource requests and limits to reduce cloud costs by 20-40%.

## The Problem

Most Kubernetes clusters have resource requests set way too high. Teams often:
- Copy-paste default configurations
- Over-provision "just to be safe"
- Don't have time to continuously optimize

This results in **20-40% wasted cloud spend**.

## The Solution

**k8s-rightsizer** analyzes your pod resource usage and automatically generates optimized recommendations for Request/Limit settings.

## Features

- 📊 Analyze actual resource usage over the last 7 days
- 💰 Compare actual usage vs requested resources
- 🎯 Generate optimization recommendations
- 📝 Generate optimized Deployment YAML files
- 🧪 Support dry-run mode
- 🌐 Both CLI and Markdown output
- 🇨🇳 Chinese documentation and support
- 🇨🇳 Optimized for Alibaba Cloud, Tencent Cloud

## Quick Start

### Installation

```bash
# From source
git clone https://github.com/flyer103/k8s-rightsizer.git
cd k8s-rightsizer
make install

# Or download binary
# Coming soon: releases page
```

### Prerequisites

- Kubernetes cluster with metrics-server installed
- kubeconfig configured with access to the cluster

### Usage

```bash
# Analyze resource usage for the last 7 days
k8s-rightsizer analyze --namespace=production --days=7

# Generate optimization recommendations
k8s-rightsizer recommend --namespace=production

# Generate optimized YAML
k8s-rightsizer generate --namespace=production --output=optimized.yaml

# Preview changes (dry-run)
k8s-rightsizer apply --namespace=production --dry-run

# Apply changes to the cluster
k8s-rightsizer apply --namespace=production
```

## Example Output

```
📊 Resource Usage Analysis
==========================

Namespace: production
  Pod: api-server
    CPU: Request=2000m, Actual Avg=300m, Peak=800m
    Memory: Request=4Gi, Actual Avg=1.2Gi, Peak=2.1Gi

💡 Optimization Recommendations
================================

Namespace: production
  Pod: api-server
    Current: Request 2000m/4Gi, Limit 4000m/8Gi
    Actual:  Avg 300m/1.2Gi, Peak 800m/2.1Gi
    Recommendation: Request 500m/1.5Gi, Limit 1000m/3Gi
    Savings: 75% CPU, 62.5% Memory
```

## How It Works

1. **Collect Metrics**: Queries metrics-server for actual resource usage
2. **Analyze Patterns**: Calculates average and peak usage over time
3. **Generate Recommendations**: Suggests optimized Request/Limit values
4. **Apply Changes**: Optionally applies changes with dry-run support

### Recommendation Strategy

- **Request** = `max(avg * 1.5, peak)`
  - Ensures enough buffer for normal operations
  - Covers peak usage scenarios

- **Limit** = `peak * 2`
  - Prevents resource starvation
  - Allows for temporary spikes

## Use Cases

### 1. Cost Optimization

Identify and reduce over-provisioned resources:
```bash
k8s-rightsizer recommend --namespace=production
```

### 2. Capacity Planning

Understand actual resource needs:
```bash
k8s-rightsizer analyze --all-namespaces
```

### 3. CI/CD Integration

Automatically optimize in your deployment pipeline:
```bash
k8s-rightsizer generate --namespace=staging --output=optimized.yaml
kubectl apply -f optimized.yaml
```

## Configuration

### Environment Variables

- `KUBECONFIG`: Path to kubeconfig file (default: `~/.kube/config`)
- `METRICS_SERVER`: Metrics server URL (default: auto-detect)

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--namespace, -n` | default | Namespace to analyze |
| `--days, -d` | 7 | Number of days to analyze |
| `--output, -o` | (stdout) | Output file path |
| `--dry-run` | false | Preview changes without applying |
| `--all-namespaces` | false | Analyze all namespaces |

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### Development

```bash
# Clone the repo
git clone https://github.com/flyer103/k8s-rightsizer.git
cd k8s-rightsizer

# Install dependencies
make deps

# Run tests
make test

# Build
make build
```

## Roadmap

- [ ] Prometheus integration for historical metrics
- [ ] Web UI dashboard
- [ ] Slack/DingTalk notifications
- [ ] Multi-cluster support
- [ ] Custom recommendation strategies
- [ ] Cost estimation (AWS/GCP/Azure/Alibaba Cloud)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- 📧 Email: flyer103@gmail.com
- 💬 Twitter: [@flyer103](https://twitter.com/flyer103)
- 🐛 Issues: [GitHub Issues](https://github.com/flyer103/k8s-rightsizer/issues)

## Acknowledgments

Inspired by:
- [OpenCost](https://github.com/opencost/opencost)
- [Kubecost](https://kubecost.com/)
- Kubernetes community

---

**Star ⭐ this repo if you find it helpful!**

Made with ❤️ by [flyer103](https://github.com/flyer103)
