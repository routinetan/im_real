package main

import (
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CodeAnalysisResult 代码分析结果
type CodeAnalysisResult struct {
	ProjectPath       string                 `json:"project_path"`
	Language          string                 `json:"language"`
	AnalysisTime      time.Time              `json:"analysis_time"`
	FilesAnalyzed     int                    `json:"files_analyzed"`
	LinesOfCode       int                    `json:"lines_of_code"`
	Complexity        map[string]int         `json:"complexity"`
	SecurityIssues    []SecurityIssue        `json:"security_issues"`
	PerformanceHints  []PerformanceHint      `json:"performance_hints"`
	Maintainability   MaintainabilityReport `json:"maintainability"`
	QualityScore      float64                `json:"quality_score"`
}

// SecurityIssue 安全问题
type SecurityIssue struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Severity  string `json:"severity"`
	Type      string `json:"type"`
	Message   string `json:"message"`
	Rule      string `json:"rule"`
}

// PerformanceHint 性能提示
type PerformanceHint struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Type    string `json:"type"`
	Message string `json:"message"`
	Impact  string `json:"impact"`
}

// MaintainabilityReport 可维护性报告
type MaintainabilityReport struct {
	CodeDuplication    float64 `json:"code_duplication"`
	FunctionLength     float64 `json:"function_length"`
	ParameterCount     float64 `json:"parameter_count"`
	NestingDepth       float64 `json:"nesting_depth"`
	Coupling           float64 `json:"coupling"`
	Cohesion           float64 `json:"cohesion"`
}

// CodeAnalyzer 代码分析器
type CodeAnalyzer struct {
	ctx context.Context
}

// NewCodeAnalyzer 创建新的代码分析器
func NewCodeAnalyzer(ctx context.Context) *CodeAnalyzer {
	return &CodeAnalyzer{
		ctx: ctx,
	}
}

// Analyze 执行代码分析
func (ca *CodeAnalyzer) Analyze(projectPath, language string, focusAreas []string) (*CodeAnalysisResult, error) {
	result := &CodeAnalysisResult{
		ProjectPath:      projectPath,
		Language:         language,
		AnalysisTime:     time.Now(),
		Complexity:       make(map[string]int),
		SecurityIssues:   []SecurityIssue{},
		PerformanceHints: []PerformanceHint{},
	}

	if err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, ".go") {
			if err := ca.analyzeGoFile(path, result); err != nil {
				fmt.Printf("分析文件 %s 时出错: %v\n", path, err)
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// 计算质量分数
	result.calculateQualityScore()

	return result, nil
}

// analyzeGoFile 分析单个Go文件
func (ca *CodeAnalyzer) analyzeGoFile(filePath string, result *CodeAnalysisResult) error {
	result.FilesAnalyzed++

	file, err := parser.ParseFile(token.NewFileSet(), filePath, nil, parser.ParseComments)
	if err != nil {
		return err
	}

	// 统计代码行数
	result.LinesOfCode += ca.countLines(file)

	// 分析AST节点
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			result.Complexity[filepath.Base(filePath)] += ca.calculateCyclomaticComplexity(node)
			ca.checkFunctionComplexity(node, filePath, result)
			ca.checkParameterCount(node, filePath, result)
			ca.checkFunctionLength(node, filePath, result)
		case *ast.IfStmt, *ast.ForStmt, *ast.SwitchStmt:
			result.Complexity[filepath.Base(filePath)]++
		case *ast.CallExpr:
			ca.checkSecurityIssues(node, filePath, result)
			ca.checkPerformanceIssues(node, filePath, result)
		}
		return true
	})

	return nil
}

// countLines 计算代码行数
func (ca *CodeAnalyzer) countLines(file *ast.File) int {
	lineCount := 0
	ast.Inspect(file, func(n ast.Node) bool {
		lineCount++
		return true
	})
	return lineCount
}

// calculateCyclomaticComplexity 计算圈复杂度
func (ca *CodeAnalyzer) calculateCyclomaticComplexity(fn *ast.FuncDecl) int {
	complexity := 1 // 基础复杂度

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.SelectStmt:
			complexity++
		case *ast.BinaryExpr:
			if expr, ok := n.(*ast.BinaryExpr); ok {
				if expr.Op == token.LAND || expr.Op == token.LOR {
					complexity++
				}
			}
		}
		return true
	})

	return complexity
}

// checkFunctionComplexity 检查函数复杂度
func (ca *CodeAnalyzer) checkFunctionComplexity(fn *ast.FuncDecl, filePath string, result *CodeAnalysisResult) {
	complexity := ca.calculateCyclomaticComplexity(fn)
	if complexity > 10 {
		result.SecurityIssues = append(result.SecurityIssues, SecurityIssue{
			File:     filePath,
			Line:     fn.Pos().Line(),
			Severity: "medium",
			Type:     "complexity",
			Message:  fmt.Sprintf("函数 %s 复杂度过高: %d", fn.Name.Name, complexity),
			Rule:     "complexity-threshold",
		})
	}
}

// checkParameterCount 检查参数数量
func (ca *CodeAnalyzer) checkParameterCount(fn *ast.FuncDecl, filePath string, result *CodeAnalysisResult) {
	if fn.Type.Params != nil && len(fn.Type.Params.List) > 5 {
		result.PerformanceHints = append(result.PerformanceHints, PerformanceHint{
			File:    filePath,
			Line:    fn.Pos().Line(),
			Type:    "design",
			Message: fmt.Sprintf("函数 %s 参数过多，建议重构", fn.Name.Name),
			Impact:  "maintainability",
		})
	}
}

// checkFunctionLength 检查函数长度
func (ca *CodeAnalyzer) checkFunctionLength(fn *ast.FuncDecl, filePath string, result *CodeAnalysisResult) {
	functionLines := fn.End() - fn.Pos()
	if functionLines > 50 {
		result.PerformanceHints = append(result.PerformanceHints, PerformanceHint{
			File:    filePath,
			Line:    fn.Pos().Line(),
			Type:    "length",
			Message: fmt.Sprintf("函数 %s 过长: %d 行，建议分解", fn.Name.Name, functionLines),
			Impact:  "maintainability",
		})
	}
}

// checkSecurityIssues 检查安全问题
func (ca *CodeAnalyzer) checkSecurityIssues(call *ast.CallExpr, filePath string, result *CodeAnalysisResult) {
	if selExpr, ok := call.Fun.(*ast.SelectorExpr); ok {
		switch selExpr.Sel.Name {
		case "Sprintf", "Printf":
			if len(call.Args) > 1 {
				result.SecurityIssues = append(result.SecurityIssues, SecurityIssue{
					File:     filePath,
					Line:     call.Pos().Line(),
					Severity: "high",
					Type:     "sql_injection",
					Message:  "可能的SQL注入风险，使用参数化查询",
					Rule:     "sql-injection-check",
				})
			}
		case "Marshal":
			result.SecurityIssues = append(result.SecurityIssues, SecurityIssue{
				File:     filePath,
				Line:     call.Pos().Line(),
				Severity: "medium",
				Type:     "serialization",
				Message:  "JSON序列化时注意敏感信息过滤",
				Rule:     "sensitive-data-check",
			})
		}
	}
}

// checkPerformanceIssues 检查性能问题
func (ca *CodeAnalyzer) checkPerformanceIssues(call *ast.CallExpr, filePath string, result *CodeAnalysisResult) {
	if selExpr, ok := call.Fun.(*ast.SelectorExpr); ok {
		switch selExpr.Sel.Name {
		case "append":
			result.PerformanceHints = append(result.PerformanceHints, PerformanceHint{
				File:    filePath,
				Line:    call.Pos().Line(),
				Type:    "memory",
				Message: "考虑使用预分配容量以提高性能",
				Impact:  "performance",
			})
		case "make":
			if len(call.Args) == 1 {
				result.PerformanceHints = append(result.PerformanceHints, PerformanceHint{
					File:    filePath,
					Line:    call.Pos().Line(),
					Type:    "memory",
					Message: "slice/map创建时预分配容量可以提高性能",
					Impact:  "performance",
				})
			}
		}
	}
}

// calculateQualityScore 计算质量分数
func (ca *CodeAnalyzer) calculateQualityScore(result *CodeAnalysisResult) {
	score := 100.0

	// 根据安全问题扣分
	for _, issue := range result.SecurityIssues {
		switch issue.Severity {
		case "high":
			score -= 20
		case "medium":
			score -= 10
		case "low":
			score -= 5
		}
	}

	// 根据性能提示扣分
	score -= float64(len(result.PerformanceHints)) * 2

	// 根据复杂度扣分
	avgComplexity := 0.0
	if len(result.Complexity) > 0 {
		for _, complexity := range result.Complexity {
			avgComplexity += float64(complexity)
		}
		avgComplexity /= float64(len(result.Complexity))
		score -= avgComplexity * 3
	}

	if score < 0 {
		score = 0
	}

	result.QualityScore = score
}

// ExportResult 导出分析结果
func (ca *CodeAnalyzer) ExportResult(result *CodeAnalysisResult, outputPath string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, data, 0644)
}

func main() {
	ctx := context.Background()
	analyzer := NewCodeAnalyzer(ctx)

	// 分析当前项目
	result, err := analyzer.Analyze(".", "go", []string{"performance", "security", "maintainability"})
	if err != nil {
		fmt.Printf("分析失败: %v\n", err)
		os.Exit(1)
	}

	// 导出结果
	if err := analyzer.ExportResult(result, "code-analysis-result.json"); err != nil {
		fmt.Printf("导出结果失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("代码分析完成，质量分数: %.2f\n", result.QualityScore)
	fmt.Printf("发现 %d 个安全问题，%d 个性能提示\n", 
		len(result.SecurityIssues), len(result.PerformanceHints))
}