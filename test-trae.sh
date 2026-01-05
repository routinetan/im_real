#!/bin/bash

# Trae 自动化工作流测试脚本
# 用于验证系统安装和功能

set -e

echo "🧪 Trae 自动化工作流测试"
echo "=========================="

# 测试颜色
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 打印函数
print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

# 测试前置条件
test_prerequisites() {
    echo "🔍 测试前置条件..."
    
    # 检查Go环境
    if command -v go &> /dev/null; then
        print_success "Go 环境已安装"
        go version
    else
        print_error "Go 环境未安装"
        exit 1
    fi
    
    # 检查项目结构
    if [ -d ".trae" ] && [ -f "Makefile" ]; then
        print_success "项目结构正确"
    else
        print_error "项目结构不完整，请先运行 install-trae.sh"
        exit 1
    fi
    
    # 检查AI智能体
    if [ -f ".trae/bin/code-analyzer" ]; then
        print_success "代码分析器已编译"
    else
        print_warning "代码分析器未编译，尝试编译..."
        make build-agents || print_error "编译失败"
    fi
}

# 测试代码分析器
test_code_analyzer() {
    echo "🤖 测试代码分析器..."
    
    if [ -f ".trae/bin/code-analyzer" ]; then
        cd .trae/agents
        ./../bin/code-analyzer
        if [ -f "code-analysis-result.json" ]; then
            print_success "代码分析器测试成功"
            cat code-analysis-result.json | head -20
        else
            print_error "代码分析器测试失败"
        fi
        cd ../..
    else
        print_error "代码分析器不存在"
    fi
}

# 测试安全扫描器
test_security_scanner() {
    echo "🔒 测试安全扫描器..."
    
    if [ -f ".trae/bin/security-scanner" ]; then
        cd .trae/agents
        ./../bin/security-scanner
        if [ -f "security-report.json" ]; then
            print_success "安全扫描器测试成功"
            echo "安全报告已生成"
        else
            print_error "安全扫描器测试失败"
        fi
        cd ../..
    else
        print_error "安全扫描器不存在"
    fi
}

# 测试性能分析器
test_performance_analyzer() {
    echo "⚡ 测试性能分析器..."
    
    if [ -f ".trae/bin/performance-analyzer" ]; then
        print_success "性能分析器存在"
        # 注意：实际性能测试需要运行中的服务
        print_warning "性能测试需要目标服务运行，跳过实际测试"
    else
        print_error "性能分析器不存在"
    fi
}

# 测试代码生成器
test_code_generator() {
    echo "🛠️  测试代码生成器..."
    
    if [ -f ".trae/bin/code-generator" ]; then
        # 测试生成测试文件
        mkdir -p test-output
        cd .trae/agents
        ./../bin/code-generator generate-tests ./../test-output ./../test-output 90.0
        if [ -d "test-output" ] && [ "$(ls -A test-output)" ]; then
            print_success "代码生成器测试成功"
        else
            print_warning "代码生成器可能需要更详细的配置"
        fi
        cd ../..
        rm -rf test-output
    else
        print_error "代码生成器不存在"
    fi
}

# 测试Makefile命令
test_makefile() {
    echo "📝 测试Makefile命令..."
    
    if [ -f "Makefile" ]; then
        # 测试帮助命令
        make help > /dev/null 2>&1
        if [ $? -eq 0 ]; then
            print_success "Makefile帮助命令正常"
        else
            print_error "Makefile帮助命令失败"
        fi
        
        # 测试构建命令
        make build > /dev/null 2>&1
        if [ $? -eq 0 ]; then
            print_success "Makefile构建命令正常"
        else
            print_warning "Makefile构建命令失败（可能需要main.go文件）"
        fi
    else
        print_error "Makefile不存在"
    fi
}

# 测试配置文件
test_configuration() {
    echo "⚙️  测试配置文件..."
    
    if [ -f ".trae/config/trae.yaml" ]; then
        print_success "Trae配置文件存在"
        # 验证YAML语法
        if command -v python3 &> /dev/null; then
            python3 -c "import yaml; yaml.safe_load(open('.trae/config/trae.yaml'))" 2>/dev/null
            if [ $? -eq 0 ]; then
                print_success "配置文件语法正确"
            else
                print_error "配置文件语法错误"
            fi
        else
            print_warning "无法验证YAML语法（需要Python3）"
        fi
    else
        print_error "Trae配置文件不存在"
    fi
}

# 测试Docker配置
test_docker_config() {
    echo "🐳 测试Docker配置..."
    
    if [ -f "Dockerfile.traefied" ]; then
        print_success "优化的Dockerfile存在"
    else
        print_warning "优化的Dockerfile不存在"
    fi
    
    if [ -f "docker-compose.traefied" ]; then
        print_success "优化的Docker Compose配置存在"
    else
        print_warning "优化的Docker Compose配置不存在"
    fi
}

# 生成测试报告
generate_test_report() {
    echo "📊 生成测试报告..."
    
    cat > test-report.md << EOF
# Trae 自动化工作流测试报告

**测试时间**: $(date)
**测试环境**: $(uname -a)

## 测试结果总结

EOF
    
    if command -v go &> /dev/null; then
        echo "- ✅ Go环境: $(go version)" >> test-report.md
    else
        echo "- ❌ Go环境: 未安装" >> test-report.md
    fi
    
    if [ -d ".trae" ]; then
        echo "- ✅ 项目结构: 完整" >> test-report.md
    else
        echo "- ❌ 项目结构: 不完整" >> test-report.md
    fi
    
    if [ -f ".trae/bin/code-analyzer" ]; then
        echo "- ✅ 代码分析器: 已编译" >> test-report.md
    else
        echo "- ❌ 代码分析器: 未编译" >> test-report.md
    fi
    
    if [ -f ".trae/bin/security-scanner" ]; then
        echo "- ✅ 安全扫描器: 已编译" >> test-report.md
    else
        echo "- ❌ 安全扫描器: 未编译" >> test-report.md
    fi
    
    if [ -f ".trae/bin/performance-analyzer" ]; then
        echo "- ✅ 性能分析器: 已编译" >> test-report.md
    else
        echo "- ❌ 性能分析器: 未编译" >> test-report.md
    fi
    
    if [ -f "Makefile" ]; then
        echo "- ✅ Makefile: 存在" >> test-report.md
    else
        echo "- ❌ Makefile: 不存在" >> test-report.md
    fi
    
    echo "" >> test-report.md
    echo "## 下一步操作" >> test-report.md
    echo "" >> test-report.md
    echo "1. 根据测试结果修复任何失败的项目" >> test-report.md
    echo "2. 运行 \`make help\` 查看可用命令" >> test-report.md
    echo "3. 运行 \`make analyze\` 开始代码分析" >> test-report.md
    echo "4. 配置AI模型API密钥" >> test-report.md
    echo "5. 集成到CI/CD流水线" >> test-report.md
    
    print_success "测试报告已生成: test-report.md"
}

# 主测试函数
main() {
    echo "开始Trae自动化工作流测试..."
    echo ""
    
    test_prerequisites
    echo ""
    
    test_configuration
    test_makefile
    echo ""
    
    test_code_analyzer
    test_security_scanner
    test_performance_analyzer
    test_code_generator
    echo ""
    
    test_docker_config
    echo ""
    
    generate_test_report
    
    echo ""
    echo "🎉 测试完成!"
    echo "查看详细报告: test-report.md"
    echo "开始使用: make help"
}

# 执行测试
main "$@"