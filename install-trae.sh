#!/bin/bash

# Trae 自动化工作流安装脚本
# 用于设置和配置基于Trae的AI辅助开发环境

set -e

echo "🚀 Trae 自动化工作流安装器"
echo "================================"

# 检查Go环境
check_go() {
    if ! command -v go &> /dev/null; then
        echo "❌ Go 未安装，请先安装 Go 1.21+"
        exit 1
    fi
    
    go_version=$(go version | awk '{print $3}' | sed 's/go//')
    echo "✅ Go 版本: $go_version"
}

# 创建目录结构
create_directories() {
    echo "📁 创建目录结构..."
    
    mkdir -p .trae/workflows
    mkdir -p .trae/agents
    mkdir -p .trae/config
    mkdir -p docs/api
    mkdir -p docs/architecture
    mkdir -p tests/unit
    mkdir -p tests/integration
    mkdir -p tests/benchmarks
    mkdir -p security
    mkdir -p performance
    mkdir -p monitoring
    mkdir -p k8s
    
    echo "✅ 目录结构创建完成"
}

# 编译Trae智能体
compile_agents() {
    echo "🔨 编译Trae智能体..."
    
    cd .trae/agents
    
    # 编译代码分析器
    echo "  编译代码分析器..."
    go build -o ../bin/code-analyzer code-analyzer.go
    
    # 编译代码生成器
    echo "  编译代码生成器..."
    go build -o ../bin/code-generator code-generator.go
    
    # 编译安全扫描器
    echo "  编译安全扫描器..."
    go build -o ../bin/security-scanner security-scanner.go
    
    # 编译性能分析器
    echo "  编译性能分析器..."
    go build -o ../bin/performance-analyzer performance-analyzer.go
    
    cd ../..
    
    echo "✅ 智能体编译完成"
}

# 创建Trae配置文件
create_config() {
    echo "⚙️  创建配置文件..."
    
    cat > .trae/config/trae.yaml << EOF
# Trae AI辅助开发配置文件

global:
  project_name: "IM System"
  language: "go"
  framework: "goframe"
  
ai_models:
  code_analysis:
    provider: "openai"
    model: "gpt-4"
    temperature: 0.1
  code_generation:
    provider: "claude"
    model: "claude-3.5-sonnet"
    temperature: 0.3
  security_analysis:
    provider: "openai"
    model: "gpt-4"
    temperature: 0.0

workflows:
  auto_testing:
    enabled: true
    coverage_target: 90
    test_types: ["unit", "integration", "benchmark"]
  security_scanning:
    enabled: true
    scan_types: ["dependencies", "code", "config"]
    severity_threshold: "medium"
  performance_monitoring:
    enabled: true
    test_duration: "60s"
    concurrent_users: 100
    target_response_time: "500ms"

notifications:
  slack:
    enabled: false
    webhook_url: ""
  email:
    enabled: false
    smtp_server: ""
    recipients: []

integrations:
  github:
    enabled: true
    token: "\${GITHUB_TOKEN}"
  docker:
    enabled: true
    registry: "your-registry.com"
  kubernetes:
    enabled: false
    cluster: ""
EOF

    echo "✅ 配置文件创建完成"
}

# 创建Makefile
create_makefile() {
    echo "📝 创建Makefile..."
    
    cat > Makefile << EOF
.PHONY: help build test lint security performance deploy clean

# 默认目标
help:
	@echo "Trae 自动化工作流命令:"
	@echo "  build       - 构建应用"
	@echo "  test        - 运行所有测试"
	@echo "  test-unit   - 运行单元测试"
	@echo "  test-integration - 运行集成测试"
	@echo "  test-benchmark - 运行基准测试"
	@echo "  lint        - 代码检查"
	@echo "  security    - 安全扫描"
	@echo "  performance - 性能测试"
	@echo "  analyze     - 代码分析"
	@echo "  generate-docs - 生成文档"
	@echo "  deploy      - 部署应用"
	@echo "  clean       - 清理构建文件"

# 构建应用
build:
	@echo "🏗️  构建应用..."
	go build -o bin/im-system ./cmd/main

# 测试相关
test: test-unit test-integration

test-unit:
	@echo "🧪 运行单元测试..."
	go test -v -coverprofile=coverage.out ./...

test-integration:
	@echo "🔗 运行集成测试..."
	go test -v ./tests/integration/...

test-benchmark:
	@echo "⚡ 运行基准测试..."
	go test -bench=. ./tests/benchmarks/

# 代码质量
lint:
	@echo "🔍 代码检查..."
	go vet ./...
	golint ./...

analyze:
	@echo "🤖 AI代码分析..."
	./.trae/bin/code-analyzer

# 安全和性能
security:
	@echo "🔒 安全扫描..."
	./.trae/bin/security-scanner

performance:
	@echo "📊 性能测试..."
	./.trae/bin/performance-analyzer

# 文档生成
generate-docs:
	@echo "📚 生成文档..."
	./.trae/bin/code-generator generate-docs goframe docs/api/ openapi3.yaml
	./.trae/bin/code-generator generate-docs goframe docs/api/ markdown

# 部署
deploy: build
	@echo "🚀 部署应用..."
	# 这里添加部署逻辑
	docker build -t im-system:latest .
	docker tag im-system:latest \${REGISTRY}/im-system:latest
	docker push \${REGISTRY}/im-system:latest

# 清理
clean:
	@echo "🧹 清理构建文件..."
	rm -rf bin/
	rm -f coverage.out
	rm -f *.json
EOF

    echo "✅ Makefile创建完成"
}

# 创建Docker配置
create_docker_config() {
    echo "🐳 创建Docker配置..."
    
    cat > Dockerfile.traefied << EOF
# 多阶段构建Dockerfile (由Trae优化)
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o im-system ./cmd/main

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/im-system .
COPY --from=builder /app/config ./config

EXPOSE 8080
CMD ["./im-system"]
EOF

    cat > docker-compose.traefied << EOF
# Trae优化的Docker Compose配置
version: '3.8'

services:
  im-system:
    build:
      context: .
      dockerfile: Dockerfile.traefied
    ports:
      - "8080:8080"
    environment:
      - GF_CONFIG_FILE=config/config.yaml
    depends_on:
      - mysql
      - redis
    restart: unless-stopped

  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: im_system
    volumes:
      - mysql_data:/var/lib/mysql
    restart: unless-stopped

  redis:
    image: redis:7-alpine
    restart: unless-stopped

volumes:
  mysql_data:
EOF

    echo "✅ Docker配置创建完成"
}

# 创建Kubernetes配置
create_k8s_config() {
    echo "☸️  创建Kubernetes配置..."
    
    mkdir -p k8s
    
    cat > k8s/deployment.yaml << EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: im-system
  labels:
    app: im-system
spec:
  replicas: 3
  selector:
    matchLabels:
      app: im-system
  template:
    metadata:
      labels:
        app: im-system
    spec:
      containers:
      - name: im-system
        image: im-system:latest
        ports:
        - containerPort: 8080
        env:
        - name: GF_CONFIG_FILE
          value: "config/config.yaml"
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: im-system-service
spec:
  selector:
    app: im-system
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: LoadBalancer
EOF

    echo "✅ Kubernetes配置创建完成"
}

# 创建监控配置
create_monitoring_config() {
    echo "📈 创建监控配置..."
    
    mkdir -p monitoring
    
    cat > monitoring/prometheus.yml << EOF
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'im-system'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
    scrape_interval: 10s

  - job_name: 'redis'
    static_configs:
      - targets: ['redis:6379']

  - job_name: 'mysql'
    static_configs:
      - targets: ['mysql:3306']
EOF

    cat > monitoring/grafana/dashboard.json << EOF
{
  "dashboard": {
    "title": "IM System监控面板",
    "panels": [
      {
        "title": "请求速率",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(http_requests_total[5m])",
            "legendFormat": "请求/秒"
          }
        ]
      },
      {
        "title": "响应时间",
        "type": "graph", 
        "targets": [
          {
            "expr": "histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))",
            "legendFormat": "95%响应时间"
          }
        ]
      }
    ]
  }
}
EOF

    echo "✅ 监控配置创建完成"
}

# 主安装流程
main() {
    echo "开始安装Trae自动化工作流..."
    
    check_go
    create_directories
    compile_agents
    create_config
    create_makefile
    create_docker_config
    create_k8s_config
    create_monitoring_config
    
    echo ""
    echo "🎉 Trae自动化工作流安装完成!"
    echo ""
    echo "使用方法:"
    echo "  make help           - 查看所有可用命令"
    echo "  make analyze        - 运行AI代码分析"
    echo "  make security       - 运行安全扫描"
    echo "  make performance    - 运行性能测试"
    echo "  make test           - 运行完整测试套件"
    echo "  make deploy         - 部署应用"
    echo ""
    echo "配置文件位置:"
    echo "  工作流配置: .trae/config/trae.yaml"
    echo "  Makefile: Makefile"
    echo ""
}

# 执行主函数
main "$@"