# K8s Resource Right-sizer

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

自动优化 Kubernetes 资源请求和限制，减少 20-40% 的云成本。

## 问题背景

大多数 Kubernetes 集群的资源请求设置都过高。团队通常会：
- 复制粘贴默认配置
- 为了"安全"而过度配置
- 没有时间持续优化

这导致了 **20-40% 的云成本浪费**。

## 解决方案

**k8s-rightsizer** 会分析你的 Pod 资源使用情况，并自动生成优化后的 Request/Limit 建议。

## 功能特点

- 📊 分析过去 7 天的实际资源使用
- 💰 对比实际使用 vs 请求资源
- 🎯 生成优化建议
- 📝 生成优化后的 Deployment YAML 文件
- 🧪 支持 dry-run 模式
- 🌐 CLI 和 Markdown 输出
- 🇨🇳 中文文档和支持
- 🇨🇳 优化阿里云、腾讯云场景

## 快速开始

### 安装

```bash
# 从源码安装
git clone https://github.com/flyer103/k8s-rightsizer.git
cd k8s-rightsizer
make install

# 或下载二进制文件
# 即将推出: releases 页面
```

### 前置要求

- 已安装 metrics-server 的 Kubernetes 集群
- 已配置好 kubeconfig 并有集群访问权限

### 使用方法

```bash
# 分析过去 7 天的资源使用
k8s-rightsizer analyze --namespace=production --days=7

# 生成优化建议
k8s-rightsizer recommend --namespace=production

# 生成优化后的 YAML
k8s-rightsizer generate --namespace=production --output=optimized.yaml

# 预览变更（dry-run）
k8s-rightsizer apply --namespace=production --dry-run

# 应用变更到集群
k8s-rightsizer apply --namespace=production
```

## 示例输出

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

## 工作原理

1. **收集指标**：从 metrics-server 查询实际资源使用情况
2. **分析模式**：计算一段时间内的平均和峰值使用
3. **生成建议**：建议优化后的 Request/Limit 值
4. **应用变更**：可选地应用变更（支持 dry-run）

### 推荐策略

- **Request** = `max(avg * 1.5, peak)`
  - 确保正常操作有足够缓冲
  - 覆盖峰值使用场景

- **Limit** = `peak * 2`
  - 防止资源饥饿
  - 允许临时峰值

## 使用场景

### 1. 成本优化

识别并减少过度配置的资源：
```bash
k8s-rightsizer recommend --namespace=production
```

### 2. 容量规划

了解实际资源需求：
```bash
k8s-rightsizer analyze --all-namespaces
```

### 3. CI/CD 集成

在部署流水线中自动优化：
```bash
k8s-rightsizer generate --namespace=staging --output=optimized.yaml
kubectl apply -f optimized.yaml
```

## 配置

### 环境变量

- `KUBECONFIG`: kubeconfig 文件路径（默认: `~/.kube/config`）
- `METRICS_SERVER`: Metrics server URL（默认: 自动检测）

### 命令行参数

| 参数 | 默认值 | 描述 |
|------|---------|-------------|
| `--namespace, -n` | default | 要分析的命名空间 |
| `--days, -d` | 7 | 分析的天数 |
| `--output, -o` | (stdout) | 输出文件路径 |
| `--dry-run` | false | 预览变更但不应用 |
| `--all-namespaces` | false | 分析所有命名空间 |

## 贡献

欢迎贡献！详情请见 [CONTRIBUTING.md](CONTRIBUTING.md)。

### 开发

```bash
# 克隆仓库
git clone https://github.com/flyer103/k8s-rightsizer.git
cd k8s-rightsizer

# 安装依赖
make deps

# 运行测试
make test

# 构建
make build
```

## 路线图

- [ ] Prometheus 集成以获取历史指标
- [ ] Web UI 仪表板
- [ ] Slack/钉钉通知
- [ ] 多集群支持
- [ ] 自定义推荐策略
- [ ] 成本估算（AWS/GCP/Azure/阿里云）

## 许可证

本项目采用 MIT 许可证 - 详情请见 [LICENSE](LICENSE) 文件。

## 支持

- 📧 邮箱: flyer103@gmail.com
- 💬 Twitter: [@flyer103](https://twitter.com/flyer103)
- 🐛 问题: [GitHub Issues](https://github.com/flyer103/k8s-rightsizer/issues)

## 致谢

灵感来源：
- [OpenCost](https://github.com/opencost/opencost)
- [Kubecost](https://kubecost.com/)
- Kubernetes 社区

---

**如果这个项目对你有帮助，请给一个 Star ⭐**

由 [flyer103](https://github.com/flyer103) 用 ❤️ 制作
