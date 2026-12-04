package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func feed(n int) <-chan any {
	ch := make(chan any, n)
	for i := 0; i < n; i++ {
		ch <- map[string]int{"i": i}
	}
	close(ch)
	return ch
}

func TestWriteBatchesBySize(t *testing.T) {
	var buf bytes.Buffer
	written, batches, err := WriteBatches(feed(25), &buf, 10, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	// 10 + 10 по размеру, 5 — финальный сброс при закрытии канала
	if written != 25 || batches != 3 {
		t.Fatalf("written=%d batches=%d", written, batches)
	}
	if lines := strings.Count(buf.String(), "\n"); lines != 25 {
		t.Fatalf("строк: %d", lines)
	}
}

func TestWriteBatchesByTimer(t *testing.T) {
	ch := make(chan any, 4)
	var buf bytes.Buffer
	done := make(chan struct{})
	var written, batches int
	go func() {
		written, batches, _ = WriteBatches(ch, &buf, 1000, 30*time.Millisecond)
		close(done)
	}()
	ch <- 1
	ch <- 2
	time.Sleep(120 * time.Millisecond) // таймер должен сбросить пакет до закрытия канала
	close(ch)
	<-done
	if written != 2 || batches != 1 {
		t.Fatalf("written=%d batches=%d", written, batches)
	}
}

func TestCollectorOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(testBody))
	}))
	defer srv.Close()

	var buf bytes.Buffer
	c := NewCollector(Config{
		Sources: []string{srv.URL + testPath, srv.URL + "/bad"}, BatchSize: 5, FlushEvery: time.Hour,
		Once: true, Timeout: 2 * time.Second,
	}, srv.Client(), parse)
	if err := c.Run(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	s := c.Stats()
	if s.Fetched != 1 || s.FetchErrors != 1 || s.Records != int64(testRecords) {
		t.Fatalf("stats: %+v", s)
	}
}

// Graceful shutdown: после отмены контекста остаток буфера всё равно записан.
func TestCollectorGracefulShutdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(testBody))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	var buf bytes.Buffer
	c := NewCollector(Config{
		Sources: []string{srv.URL + testPath}, Interval: 20 * time.Millisecond, BatchSize: 1000,
		FlushEvery: time.Hour, Timeout: time.Second,
	}, srv.Client(), parse)
	done := make(chan error)
	go func() { done <- c.Run(ctx, &buf) }()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run не завершился после отмены")
	}
	s := c.Stats()
	if s.Records == 0 || int(s.Records) != strings.Count(buf.String(), "\n") {
		t.Fatalf("records=%d, строк в файле=%d", s.Records, strings.Count(buf.String(), "\n"))
	}
}
