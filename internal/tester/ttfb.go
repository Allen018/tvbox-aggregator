// Package tester 实现订阅源连接速度探测：仅测量 HTTP 响应首字节时间（TTFB），
// 不做 m3u8 解析与线路测速。适用于采集站、爬虫站、订阅配置等全部源类型。
package tester

import (
	"context"
	"io"
	"net/http"
	"time"

	"tvbox-aggregator/internal/model"
)

// defaultUserAgent 探测请求使用的浏览器 UA。
const defaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"

// TTFBProber 订阅源连接速度探测器。
type TTFBProber struct {
	client  *http.Client
	timeout time.Duration
}

// NewTTFBProber 创建探测器，复用抓取器的连接池，单源超时强制熔断。
func NewTTFBProber(client *http.Client, timeout time.Duration) *TTFBProber {
	return &TTFBProber{client: client, timeout: timeout}
}

// ProbeResult 单次探测结果。
type ProbeResult struct {
	TTFBMs int64 `json:"ttfb_ms"`
	Status int   `json:"status"`
}

// Probe 对单个 URL 做连接速度探测：GET 请求，测量首字节时间（TTFB）。
//
// 处理策略：
//   - HTTP 200 → 连接成功，记录 TTFB；
//   - 403/503 → 海外封锁，返回 *model.HTTPStatusError；
//   - 其他 4xx/5xx → 返回 *model.HTTPStatusError；
//   - 超时（默认 5 秒）强制熔断，单源故障绝不阻塞全局。
func (p *TTFBProber) Probe(ctx context.Context, url string, headers map[string]string) (ProbeResult, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ProbeResult{}, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "*/*")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := p.client.Do(req)
	if err != nil {
		return ProbeResult{}, err
	}
	defer resp.Body.Close()
	// 读取少量响应体以触发完整响应
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	ttfb := time.Since(start)

	res := ProbeResult{
		TTFBMs: int64(ttfb.Milliseconds()),
		Status: resp.StatusCode,
	}
	if res.TTFBMs <= 0 {
		// 时钟精度兜底：本地回环响应可能低于时钟粒度，记 1ms
		res.TTFBMs = 1
	}
	if resp.StatusCode >= 400 {
		return res, &model.HTTPStatusError{Status: resp.StatusCode, URL: url}
	}
	return res, nil
}
