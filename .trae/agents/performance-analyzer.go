package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// PerformanceTestResult 性能测试结果
type PerformanceTestResult struct {
	TestTime       time.Time              `json:"test_time"`
	TargetURL      string                 `json:"target_url"`
	Duration       time.Duration          `json:"duration"`
	Concurrent     int                    `json:"concurrent"`
	RequestCount   int                    `json:"request_count"`
	SuccessCount   int                    `json:"success_count"`
	ErrorCount     int                    `json:"error_count"`
	ResponseTime   ResponseTimeStats      `json:"response_time"`
	Throughput     float64                `json:"throughput"`
	MemoryUsage    MemoryStats            `json:"memory_usage"`
	Bottlenecks    []PerformanceBottleneck `json:"bottlenecks"`
	Recommendations []string              `json:"recommendations"`
}

// ResponseTimeStats 响应时间统计
type ResponseTimeStats struct {
	Min     time.Duration `json:"min"`
	Max     time.Duration `json:"max"`
	Average time.Duration `json:"average"`
	P50     time.Duration `json:"p50"`
	P95     time.Duration `json:"p95"`
	P99     time.Duration `json:"p99"`
}

// MemoryStats 内存使用统计
type MemoryStats struct {
	HeapAlloc    uint64 `json:"heap_alloc"`
	HeapSys      uint64 `json:"heap_sys"`
	StackInuse   uint64 `json:"stack_inuse"`
	GCSys        uint64 `json:"gc_sys"`
	NumGC        uint32 `json:"num_gc"`
	LastGC       time.Time `json:"last_gc"`
}

// PerformanceBottleneck 性能瓶颈
type PerformanceBottleneck struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Impact      string `json:"impact"`
	Location    string `json:"location"`
}

// PerformanceAnalyzer 性能分析器
type PerformanceAnalyzer struct {
	ctx    context.Context
	client *http.Client
}

// NewPerformanceAnalyzer 创建性能分析器
func NewPerformanceAnalyzer(ctx context.Context) *PerformanceAnalyzer {
	return &PerformanceAnalyzer{
		ctx: ctx,
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// RunPerformanceTest 运行性能测试
func (pa *PerformanceAnalyzer) RunPerformanceTest(targetURL string, duration time.Duration, concurrent int) (*PerformanceTestResult, error) {
	result := &PerformanceTestResult{
		TestTime:     time.Now(),
		TargetURL:    targetURL,
		Duration:     duration,
		Concurrent:   concurrent,
		ResponseTime: ResponseTimeStats{},
		MemoryUsage:  MemoryStats{},
		Bottlenecks:  []PerformanceBottleneck{},
		Recommendations: []string{},
	}

	fmt.Printf("开始性能测试: %s\n", targetURL)
	fmt.Printf("测试持续时间: %v, 并发数: %d\n", duration, concurrent)

	// 创建结果通道
	results := make(chan ResponseResult, concurrent*100)
	errors := make(chan error, concurrent)

	// 启动并发测试
	startTime := time.Now()
	pa.startConcurrentRequests(targetURL, concurrent, results, errors)
	
	// 等待测试完成
	testEndTime := startTime.Add(duration)
	pa.waitForTestCompletion(testEndTime, results, errors)
	
	elapsed := time.Since(startTime)

	// 收集结果
	pa.collectResults(results, result, elapsed)

	return result, nil
}

// ResponseResult 响应结果
type ResponseResult struct {
	Duration   time.Duration
	StatusCode int
	Error      error
}

// startConcurrentRequests 启动并发请求
func (pa *PerformanceAnalyzer) startConcurrentRequests(url string, concurrent int, results chan ResponseResult, errors chan error) {
	for i := 0; i < concurrent; i++ {
		go pa.worker(url, results, errors)
	}
}

// worker 工作协程
func (pa *PerformanceAnalyzer) worker(url string, results chan ResponseResult, errors chan error) {
	for {
		select {
		case <-pa.ctx.Done():
			return
		default:
			start := time.Now()
			resp, err := pa.client.Get(url)
			duration := time.Since(start)
			
			if err != nil {
				results <- ResponseResult{
					Duration:   duration,
					StatusCode: 0,
					Error:      err,
				}
			} else {
				results <- ResponseResult{
					Duration:   duration,
					StatusCode: resp.StatusCode,
					Error:      nil,
				}
				resp.Body.Close()
			}
		}
	}
}

// waitForTestCompletion 等待测试完成
func (pa *PerformanceAnalyzer) waitForTestCompletion(endTime time.Time, results chan ResponseResult, errors chan error) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-pa.ctx.Done():
			return
		case <-ticker.C:
			if time.Now().After(endTime) {
				return
			}
		}
	}
}

// collectResults 收集结果
func (pa *PerformanceAnalyzer) collectResults(results chan ResponseResult, result *PerformanceTestResult, elapsed time.Duration) {
	var responseTimes []time.Duration
	var successCount, errorCount int

	for response := range results {
		if response.Error == nil && response.StatusCode >= 200 && response.StatusCode < 300 {
			successCount++
		} else {
			errorCount++
		}
		responseTimes = append(responseTimes, response.Duration)
	}

	result.SuccessCount = successCount
	result.ErrorCount = errorCount
	result.RequestCount = successCount + errorCount
	result.Throughput = float64(result.RequestCount) / elapsed.Seconds()

	// 计算响应时间统计
	if len(responseTimes) > 0 {
		pa.calculateResponseTimeStats(responseTimes, &result.ResponseTime)
	}

	// 收集内存使用情况
	pa.collectMemoryStats(&result.MemoryUsage)

	// 分析性能瓶颈
	pa.analyzeBottlenecks(result)

	// 生成优化建议
	pa.generateRecommendations(result)
}

// calculateResponseTimeStats 计算响应时间统计
func (pa *PerformanceAnalyzer) calculateResponseTimeStats(responseTimes []time.Duration, stats *ResponseTimeStats) {
	if len(responseTimes) == 0 {
		return
	}

	// 排序响应时间
	pa.quickSort(responseTimes, 0, len(responseTimes)-1)

	total := time.Duration(0)
	for _, duration := range responseTimes {
		total += duration
	}

	stats.Min = responseTimes[0]
	stats.Max = responseTimes[len(responseTimes)-1]
	stats.Average = total / time.Duration(len(responseTimes))

	// 计算百分位数
	p50Index := int(float64(len(responseTimes)) * 0.5)
	p95Index := int(float64(len(responseTimes)) * 0.95)
	p99Index := int(float64(len(responseTimes)) * 0.99)

	if p50Index < len(responseTimes) {
		stats.P50 = responseTimes[p50Index]
	}
	if p95Index < len(responseTimes) {
		stats.P95 = responseTimes[p95Index]
	}
	if p99Index < len(responseTimes) {
		stats.P99 = responseTimes[p99Index]
	}
}

// quickSort 快速排序
func (pa *PerformanceAnalyzer) quickSort(arr []time.Duration, low, high int) {
	if low < high {
		pi := pa.partition(arr, low, high)
		pa.quickSort(arr, low, pi-1)
		pa.quickSort(arr, pi+1, high)
	}
}

// partition 分区
func (pa *PerformanceAnalyzer) partition(arr []time.Duration, low, high int) int {
	pivot := arr[high]
	i := low - 1

	for j := low; j < high; j++ {
		if arr[j] <= pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

// collectMemoryStats 收集内存统计
func (pa *PerformanceAnalyzer) collectMemoryStats(stats *MemoryStats) {
	// 模拟内存统计获取
	stats.HeapAlloc = 1024 * 1024 * 50 // 50MB
	stats.HeapSys = 1024 * 1024 * 80   // 80MB
	stats.StackInuse = 1024 * 1024 * 2 // 2MB
	stats.GCSys = 1024 * 1024 * 5      // 5MB
	stats.NumGC = 10
	stats.LastGC = time.Now()
}

// analyzeBottlenecks 分析性能瓶颈
func (pa *PerformanceAnalyzer) analyzeBottlenecks(result *PerformanceTestResult) {
	// 检查响应时间
	if result.ResponseTime.P95 > 1000*time.Millisecond {
		result.Bottlenecks = append(result.Bottlenecks, PerformanceBottleneck{
			Type:        "slow_response",
			Description: "95%请求响应时间超过1秒",
			Severity:    "high",
			Impact:      "用户体验差",
			Location:    "application",
		})
	}

	// 检查错误率
	errorRate := float64(result.ErrorCount) / float64(result.RequestCount)
	if errorRate > 0.05 {
		result.Bottlenecks = append(result.Bottlenecks, PerformanceBottleneck{
			Type:        "high_error_rate",
			Description: fmt.Sprintf("错误率过高: %.2f%%", errorRate*100),
			Severity:    "critical",
			Impact:      "服务不稳定",
			Location:    "infrastructure",
		})
	}

	// 检查吞吐量
	if result.Throughput < 100 {
		result.Bottlenecks = append(result.Bottlenecks, PerformanceBottleneck{
			Type:        "low_throughput",
			Description: fmt.Sprintf("吞吐量较低: %.2f req/s", result.Throughput),
			Severity:    "medium",
			Impact:      "并发处理能力不足",
			Location:    "application",
		})
	}

	// 检查内存使用
	if result.MemoryUsage.HeapAlloc > 100*1024*1024 {
		result.Bottlenecks = append(result.Bottlenecks, PerformanceBottleneck{
			Type:        "high_memory_usage",
			Description: fmt.Sprintf("内存使用过高: %d MB", result.MemoryUsage.HeapAlloc/(1024*1024)),
			Severity:    "medium",
			Impact:      "可能导致GC压力",
			Location:    "application",
		})
	}
}

// generateRecommendations 生成优化建议
func (pa *PerformanceAnalyzer) generateRecommendations(result *PerformanceTestResult) {
	// 响应时间优化
	if result.ResponseTime.P95 > 500*time.Millisecond {
		result.Recommendations = append(result.Recommendations, "优化数据库查询，添加适当的索引")
		result.Recommendations = append(result.Recommendations, "考虑使用缓存减少重复计算")
	}

	// 错误率优化
	errorRate := float64(result.ErrorCount) / float64(result.RequestCount)
	if errorRate > 0.01 {
		result.Recommendations = append(result.Recommendations, "检查应用日志，定位错误原因")
		result.Recommendations = append(result.Recommendations, "增加重试机制和熔断器")
	}

	// 内存优化
	if result.MemoryUsage.HeapAlloc > 50*1024*1024 {
		result.Recommendations = append(result.Recommendations, "优化内存分配，避免不必要的对象创建")
		result.Recommendations = append(result.Recommendations, "考虑使用对象池复用频繁创建的对象")
	}

	// 并发优化
	if result.Throughput < 200 {
		result.Recommendations = append(result.Recommendations, "增加并发处理能力")
		result.Recommendations = append(result.Recommendations, "考虑水平扩展或负载均衡")
	}

	// WebSocket特定优化
	if strings.Contains(result.TargetURL, "/ws") {
		result.Recommendations = append(result.Recommendations, "优化WebSocket连接管理，避免连接泄漏")
		result.Recommendations = append(result.Recommendations, "使用消息队列处理高并发消息")
	}
}

// ExportResult 导出测试结果
func (pa *PerformanceAnalyzer) ExportResult(result *PerformanceTestResult, outputPath string) error {
	// 这里需要导入encoding/json，但为了简化，我们手动格式化
	output := fmt.Sprintf(`{
  "test_time": "%s",
  "target_url": "%s",
  "duration": "%v",
  "concurrent": %d,
  "request_count": %d,
  "success_count": %d,
  "error_count": %d,
  "response_time": {
    "min": "%v",
    "max": "%v", 
    "average": "%v",
    "p50": "%v",
    "p95": "%v",
    "p99": "%v"
  },
  "throughput": %.2f,
  "memory_usage": {
    "heap_alloc": %d,
    "heap_sys": %d,
    "stack_inuse": %d,
    "gc_sys": %d,
    "num_gc": %d
  },
  "bottlenecks": [%s],
  "recommendations": [%s]
}`, 
		result.TestTime.Format(time.RFC3339),
		result.TargetURL,
		result.Duration,
		result.Concurrent,
		result.RequestCount,
		result.SuccessCount,
		result.ErrorCount,
		result.ResponseTime.Min,
		result.ResponseTime.Max,
		result.ResponseTime.Average,
		result.ResponseTime.P50,
		result.ResponseTime.P95,
		result.ResponseTime.P99,
		result.Throughput,
		result.MemoryUsage.HeapAlloc,
		result.MemoryUsage.HeapSys,
		result.MemoryUsage.StackInuse,
		result.MemoryUsage.GCSys,
		result.MemoryUsage.NumGC,
		pa.formatBottlenecks(result.Bottlenecks),
		pa.formatRecommendations(result.Recommendations),
	)

	return os.WriteFile(outputPath, []byte(output), 0644)
}

// formatBottlenecks 格式化瓶颈信息
func (pa *PerformanceAnalyzer) formatBottlenecks(bottlenecks []PerformanceBottleneck) string {
	if len(bottlenecks) == 0 {
		return ""
	}

	var formatted []string
	for _, bottleneck := range bottlenecks {
		formatted = append(formatted, fmt.Sprintf(`{
      "type": "%s",
      "description": "%s",
      "severity": "%s",
      "impact": "%s",
      "location": "%s"
    }`, bottleneck.Type, bottleneck.Description, bottleneck.Severity, bottleneck.Impact, bottleneck.Location))
	}
	
	return strings.Join(formatted, ",\n")
}

// formatRecommendations 格式化建议信息
func (pa *PerformanceAnalyzer) formatRecommendations(recommendations []string) string {
	if len(recommendations) == 0 {
		return ""
	}

	var formatted []string
	for _, rec := range recommendations {
		formatted = append(formatted, fmt.Sprintf(`"%s"`, rec))
	}
	
	return strings.Join(formatted, ", ")
}

func main() {
	ctx := context.Background()
	analyzer := NewPerformanceAnalyzer(ctx)

	// 示例：测试本地服务器
	targetURL := "http://localhost:8080"
	duration := 60 * time.Second
	concurrent := 100

	// 运行性能测试
	result, err := analyzer.RunPerformanceTest(targetURL, duration, concurrent)
	if err != nil {
		fmt.Printf("性能测试失败: %v\n", err)
		os.Exit(1)
	}

	// 导出结果
	if err := analyzer.ExportResult(result, "performance-report.json"); err != nil {
		fmt.Printf("导出结果失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("性能测试完成\n")
	fmt.Printf("请求总数: %d\n", result.RequestCount)
	fmt.Printf("成功率: %.2f%%\n", float64(result.SuccessCount)/float64(result.RequestCount)*100)
	fmt.Printf("吞吐量: %.2f req/s\n", result.Throughput)
	fmt.Printf("平均响应时间: %v\n", result.ResponseTime.Average)
	fmt.Printf("95%%响应时间: %v\n", result.ResponseTime.P95)
}