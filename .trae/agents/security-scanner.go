package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SecurityScanResult 安全扫描结果
type SecurityScanResult struct {
	ScanTime          time.Time              `json:"scan_time"`
	Target            string                 `json:"target"`
	ScanType          []string               `json:"scan_type"`
	DependencyIssues  []DependencyIssue      `json:"dependency_issues"`
	CodeVulnerabilities []CodeVulnerability   `json:"code_vulnerabilities"`
	ConfigurationIssues []ConfigurationIssue `json:"configuration_issues"`
	OverallRisk       string                 `json:"overall_risk"`
	RiskScore         int                    `json:"risk_score"`
}

// DependencyIssue 依赖安全问题
type DependencyIssue struct {
	Package    string `json:"package"`
	Version    string `json:"version"`
	Severity   string `json:"severity"`
	CVE        string `json:"cve"`
	Description string `json:"description"`
	FixedVersion string `json:"fixed_version"`
}

// CodeVulnerability 代码漏洞
type CodeVulnerability struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Type     string `json:"type"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	CWE      string `json:"cwe"`
	Code     string `json:"code"`
}

// ConfigurationIssue 配置问题
type ConfigurationIssue struct {
	File     string `json:"file"`
	Type     string `json:"type"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Key      string `json:"key"`
	Value    string `json:"value"`
}

// SecurityScanner 安全扫描器
type SecurityScanner struct {
	ctx context.Context
}

// NewSecurityScanner 创建安全扫描器
func NewSecurityScanner(ctx context.Context) *SecurityScanner {
	return &SecurityScanner{
		ctx: ctx,
	}
}

// Scan 执行安全扫描
func (ss *SecurityScanner) Scan(target string, scanTypes []string) (*SecurityScanResult, error) {
	result := &SecurityScanResult{
		ScanTime:              time.Now(),
		Target:                target,
		ScanType:              scanTypes,
		DependencyIssues:      []DependencyIssue{},
		CodeVulnerabilities:   []CodeVulnerability{},
		ConfigurationIssues:   []ConfigurationIssue{},
	}

	// 执行依赖扫描
	if contains(scanTypes, "dependencies") || contains(scanTypes, "all") {
		if err := ss.scanDependencies(target, result); err != nil {
			fmt.Printf("依赖扫描失败: %v\n", err)
		}
	}

	// 执行代码漏洞扫描
	if contains(scanTypes, "code") || contains(scanTypes, "all") {
		if err := ss.scanCodeVulnerabilities(target, result); err != nil {
			fmt.Printf("代码漏洞扫描失败: %v\n", err)
		}
	}

	// 执行配置扫描
	if contains(scanTypes, "config") || contains(scanTypes, "all") {
		if err := ss.scanConfiguration(target, result); err != nil {
			fmt.Printf("配置扫描失败: %v\n", err)
		}
	}

	// 计算总体风险
	ss.calculateOverallRisk(result)

	return result, nil
}

// scanDependencies 扫描依赖安全
func (ss *SecurityScanner) scanDependencies(target string, result *SecurityScanResult) error {
	goModPath := filepath.Join(target, "go.mod")
	if _, err := os.Stat(goModPath); os.IsNotExist(err) {
		return nil
	}

	content, err := os.ReadFile(goModPath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "require") {
			// 解析依赖信息
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				pkgVersion := parts[1]
				parts = strings.Split(pkgVersion, " ")
				if len(parts) == 2 {
					pkg, version := parts[0], parts[1]
					// 模拟已知漏洞检查
					if ss.checkKnownVulnerabilities(pkg, version) {
						result.DependencyIssues = append(result.DependencyIssues, DependencyIssue{
							Package:      pkg,
							Version:      version,
							Severity:     "high",
							CVE:          "CVE-2023-1234",
							Description:  fmt.Sprintf("包 %s 版本 %s 存在已知安全漏洞", pkg, version),
							FixedVersion: "最新版本",
						})
					}
				}
			}
		}
	}

	return nil
}

// scanCodeVulnerabilities 扫描代码漏洞
func (ss *SecurityScanner) scanCodeVulnerabilities(target string, result *SecurityScanResult) error {
	return filepath.Walk(target, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, ".go") {
			return ss.scanGoFile(path, result)
		}
		return nil
	})
}

// scanGoFile 扫描Go文件
func (ss *SecurityScanner) scanGoFile(filePath string, result *SecurityScanResult) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		
		// 检查SQL注入风险
		if strings.Contains(line, "Sprintf") && strings.Contains(line, "\"SELECT\"") {
			result.CodeVulnerabilities = append(result.CodeVulnerabilities, CodeVulnerability{
				File:     filePath,
				Line:     i + 1,
				Type:     "sql_injection",
				Severity: "high",
				Message:  "可能的SQL注入风险，使用Sprintf构建SQL语句",
				CWE:      "CWE-89",
				Code:     line,
			})
		}

		// 检查硬编码密码
		if strings.Contains(strings.ToLower(line), "password") && strings.Contains(line, "=") {
			if strings.Contains(line, "\"") || strings.Contains(line, "`") {
				result.CodeVulnerabilities = append(result.CodeVulnerabilities, CodeVulnerability{
					File:     filePath,
					Line:     i + 1,
					Type:     "hardcoded_secret",
					Severity: "medium",
					Message:  "可能的硬编码密码或密钥",
					CWE:      "CWE-798",
					Code:     line,
				})
			}
		}

		// 检查不安全的随机数生成
		if strings.Contains(line, "rand.Seed") {
			result.CodeVulnerabilities = append(result.CodeVulnerabilities, CodeVulnerability{
				File:     filePath,
				Line:     i + 1,
				Type:     "weak_random",
				Severity: "medium",
				Message:  "使用不安全的随机数种子，建议使用crypto/rand",
				CWE:      "CWE-338",
				Code:     line,
			})
		}

		// 检查不安全的JSON解析
		if strings.Contains(line, "json.Unmarshal") && strings.Contains(line, "interface{}") {
			result.CodeVulnerabilities = append(result.CodeVulnerabilities, CodeVulnerability{
				File:     filePath,
				Line:     i + 1,
				Type:     "unsafe_json",
				Severity: "low",
				Message:  "使用不安全的JSON解析，可能导致拒绝服务攻击",
				CWE:      "CWE-20",
				Code:     line,
			})
		}
	}

	return nil
}

// scanConfiguration 扫描配置安全
func (ss *SecurityScanner) scanConfiguration(target string, result *SecurityScanResult) error {
	configFiles := []string{
		filepath.Join(target, "config", "config.yaml"),
		filepath.Join(target, ".env"),
		filepath.Join(target, "config.yaml"),
		filepath.Join(target, "docker-compose.yml"),
	}

	for _, configFile := range configFiles {
		if _, err := os.Stat(configFile); err == nil {
			if err := ss.scanConfigFile(configFile, result); err != nil {
				fmt.Printf("扫描配置文件 %s 失败: %v\n", configFile, err)
			}
		}
	}

	return nil
}

// scanConfigFile 扫描配置文件
func (ss *SecurityScanner) scanConfigFile(configFile string, result *SecurityScanResult) error {
	content, err := os.ReadFile(configFile)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		
		// 检查弱密码配置
		if strings.Contains(strings.ToLower(line), "password") {
			if strings.Contains(line, "123456") || strings.Contains(line, "password") || 
			   strings.Contains(line, "admin") {
				result.ConfigurationIssues = append(result.ConfigurationIssues, ConfigurationIssue{
					File:     configFile,
					Type:     "weak_password",
					Severity: "high",
					Message:  "发现弱密码配置",
					Key:      "password",
					Value:    line,
				})
			}
		}

		// 检查不安全的JWT配置
		if strings.Contains(line, "jwt_secret") {
			if strings.Contains(line, "secret") || strings.Contains(line, "key") {
				result.ConfigurationIssues = append(result.ConfigurationIssues, ConfigurationIssue{
					File:     configFile,
					Type:     "weak_jwt_secret",
					Severity: "medium",
					Message:  "JWT密钥可能过于简单",
					Key:      "jwt_secret",
					Value:    line,
				})
			}
		}

		// 检查调试模式
		if strings.Contains(line, "debug") && strings.Contains(line, "true") {
			result.ConfigurationIssues = append(result.ConfigurationIssues, ConfigurationIssue{
				File:     configFile,
				Type:     "debug_mode",
				Severity: "medium",
				Message:  "生产环境不应启用调试模式",
				Key:      "debug",
				Value:    line,
			})
		}
	}

	return nil
}

// checkKnownVulnerabilities 检查已知漏洞
func (ss *SecurityScanner) checkKnownVulnerabilities(pkg, version string) bool {
	// 模拟已知漏洞数据库
	knownVulns := map[string][]string{
		"github.com/gin-gonic/gin": {"v1.9.0"},
		"github.com/gogf/gf": {"v2.7.0"},
	}

	if versions, exists := knownVulns[pkg]; exists {
		for _, vulnVersion := range versions {
			if strings.Contains(version, vulnVersion) {
				return true
			}
		}
	}

	return false
}

// calculateOverallRisk 计算总体风险
func (ss *SecurityScanner) calculateOverallRisk(result *SecurityScanResult) {
	score := 0

	// 依赖问题评分
	for _, issue := range result.DependencyIssues {
		switch issue.Severity {
		case "critical":
			score += 25
		case "high":
			score += 15
		case "medium":
			score += 8
		case "low":
			score += 3
		}
	}

	// 代码漏洞评分
	for _, vuln := range result.CodeVulnerabilities {
		switch vuln.Severity {
		case "critical":
			score += 20
		case "high":
			score += 12
		case "medium":
			score += 6
		case "low":
			score += 2
		}
	}

	// 配置问题评分
	for _, issue := range result.ConfigurationIssues {
		switch issue.Severity {
		case "critical":
			score += 15
		case "high":
			score += 10
		case "medium":
			score += 5
		case "low":
			score += 2
		}
	}

	result.RiskScore = score

	if score >= 50 {
		result.OverallRisk = "critical"
	} else if score >= 30 {
		result.OverallRisk = "high"
	} else if score >= 15 {
		result.OverallRisk = "medium"
	} else {
		result.OverallRisk = "low"
	}
}

// ExportResult 导出扫描结果
func (ss *SecurityScanner) ExportResult(result *SecurityScanResult, outputPath string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, data, 0644)
}

// contains 检查切片是否包含指定元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func main() {
	ctx := context.Background()
	scanner := NewSecurityScanner(ctx)

	// 扫描当前目录
	result, err := scanner.Scan(".", []string{"all"})
	if err != nil {
		fmt.Printf("安全扫描失败: %v\n", err)
		os.Exit(1)
	}

	// 导出结果
	if err := scanner.ExportResult(result, "security-report.json"); err != nil {
		fmt.Printf("导出结果失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("安全扫描完成\n")
	fmt.Printf("总体风险等级: %s (分数: %d)\n", result.OverallRisk, result.RiskScore)
	fmt.Printf("发现 %d 个依赖问题，%d 个代码漏洞，%d 个配置问题\n",
		len(result.DependencyIssues),
		len(result.CodeVulnerabilities),
		len(result.ConfigurationIssues))
}