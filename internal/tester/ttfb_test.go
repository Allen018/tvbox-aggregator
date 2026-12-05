package tester

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tvbox-aggregator/internal/model"
)

func TestTTFBProberOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	p := NewTTFBProber(srv.Client(), 2*time.Second)
	res, err := p.Probe(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatalf("Probe 报错: %v", err)
	}
	if res.TTFBMs <= 0 {
		t.Errorf("TTFB 应大于 0，实际 %d", res.TTFBMs)
	}
	if res.Status != http.StatusOK {
		t.Errorf("Status=%d", res.Status)
	}
}

func TestTTFBProberHTTPStatus(t *testing.T) {
	for _, code := range []int{http.StatusForbidden, http.StatusServiceUnavailable, http.StatusInternalServerError} {
		code := code
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
		}))
		p := NewTTFBProber(srv.Client(), 2*time.Second)
		_, err := p.Probe(context.Background(), srv.URL, nil)
		srv.Close()
		if err == nil {
			t.Errorf("期望 HTTP %d 返回错误", code)
			continue
		}
		var he *model.HTTPStatusError
		if !errors.As(err, &he) || he.Status != code {
			t.Errorf("HTTP %d 错误类型错误: %v", code, err)
		}
	}
}

func TestTTFBProberTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p := NewTTFBProber(srv.Client(), 50*time.Millisecond)
	if _, err := p.Probe(context.Background(), srv.URL, nil); err == nil {
		t.Error("超时应返回错误")
	}
}
