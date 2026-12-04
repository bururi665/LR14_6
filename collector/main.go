package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	var (
		sources  = flag.String("sources", strings.Join(defaultSources, ","), "URL источников через запятую")
		outDir   = flag.String("out", "data", "каталог для JSON Lines")
		interval = flag.Duration("interval", 10*time.Second, "период опроса")
		batch    = flag.Int("batch", 100, "размер пакета записи")
		flushDur = flag.Duration("flush", 3*time.Second, "максимальное ожидание перед записью пакета")
		once     = flag.Bool("once", false, "один проход и выход")
		duration = flag.Duration("duration", 0, "остановиться через это время (0 — до сигнала)")
		timeout  = flag.Duration("timeout", 5*time.Second, "таймаут HTTP-запроса")
	)
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	path := filepath.Join(*outDir, fmt.Sprintf("%s-%s.jsonl", datasetName, time.Now().UTC().Format("20060102T150405")))
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *duration)
		defer cancel()
	}

	c := NewCollector(Config{
		Sources:    strings.Split(*sources, ","),
		Interval:   *interval,
		BatchSize:  *batch,
		FlushEvery: *flushDur,
		Once:       *once,
		Timeout:    *timeout,
	}, &http.Client{}, parse)

	log.Printf("INFO  сборщик запущен, вывод: %s", path)
	if err := c.Run(ctx, f); err != nil {
		log.Fatalf("ERROR %v", err)
	}
	s := c.Stats()
	log.Printf("INFO  готово: опросов=%d, ошибок=%d, записей=%d, пакетов=%d", s.Fetched, s.FetchErrors, s.Records, s.Batches)
}
