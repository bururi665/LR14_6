package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// ParseFunc превращает тело ответа источника в записи для JSON Lines.
type ParseFunc func(source string, body []byte, now time.Time) ([]any, error)

type Config struct {
	Sources    []string
	Interval   time.Duration // период опроса
	BatchSize  int           // записать, когда накопилось N записей
	FlushEvery time.Duration // ...или прошло T времени
	Once       bool          // один проход и выход
	Timeout    time.Duration // таймаут HTTP-запроса
	Buffer     int           // ёмкость канала между сборщиками и писателем
}

type Stats struct {
	Fetched     int64
	FetchErrors int64
	Records     int64
	Batches     int64
}

// Collector опрашивает источники параллельно (по горутине на источник) и отдаёт записи писателю через буферизованный канал.
type Collector struct {
	cfg    Config
	client *http.Client
	parse  ParseFunc
	stats  Stats
}

func NewCollector(cfg Config, client *http.Client, parse ParseFunc) *Collector {
	if cfg.Buffer <= 0 {
		cfg.Buffer = 256
	}
	return &Collector{cfg: cfg, client: client, parse: parse}
}

func (c *Collector) Stats() Stats {
	return Stats{
		Fetched:     atomic.LoadInt64(&c.stats.Fetched),
		FetchErrors: atomic.LoadInt64(&c.stats.FetchErrors),
		Records:     atomic.LoadInt64(&c.stats.Records),
		Batches:     atomic.LoadInt64(&c.stats.Batches),
	}
}

// Run работает, пока ctx не отменён (SIGINT/SIGTERM) или не закончится единственный проход (Once).
// Graceful shutdown: новые опросы не запускаются, уже начатые запросы дожидаются, канал закрывается,
// писатель сбрасывает остаток буфера на диск, и только затем Run возвращается.
func (c *Collector) Run(ctx context.Context, out io.Writer) error {
	records := make(chan any, c.cfg.Buffer)

	var writerDone sync.WaitGroup
	var writeErr error
	writerDone.Add(1)
	go func() {
		defer writerDone.Done()
		written, batches, err := WriteBatches(records, out, c.cfg.BatchSize, c.cfg.FlushEvery)
		atomic.AddInt64(&c.stats.Records, int64(written))
		atomic.AddInt64(&c.stats.Batches, int64(batches))
		writeErr = err
	}()

	var inflight sync.WaitGroup
	poll := func() {
		for _, src := range c.cfg.Sources {
			inflight.Add(1)
			go func(src string) {
				defer inflight.Done()
				c.fetchOne(src, records)
			}(src)
		}
	}

	poll()
	if !c.cfg.Once {
		ticker := time.NewTicker(c.cfg.Interval)
		defer ticker.Stop()
	loop:
		for {
			select {
			case <-ctx.Done():
				log.Println("получен сигнал остановки: дожидаюсь текущих запросов и сбрасываю буфер")
				break loop
			case <-ticker.C:
				poll()
			}
		}
	}

	inflight.Wait()
	close(records)
	writerDone.Wait()
	return writeErr
}

// fetchOne использует собственный контекст с таймаутом: отмена по сигналу не обрывает уже идущие запросы.
func (c *Collector) fetchOne(src string, out chan<- any) {
	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		atomic.AddInt64(&c.stats.FetchErrors, 1)
		log.Printf("ERROR %s: %v", src, err)
		return
	}
	resp, err := c.client.Do(req)
	if err != nil {
		atomic.AddInt64(&c.stats.FetchErrors, 1)
		log.Printf("ERROR %s: %v", src, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		atomic.AddInt64(&c.stats.FetchErrors, 1)
		log.Printf("ERROR %s: HTTP %d", src, resp.StatusCode)
		return
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		atomic.AddInt64(&c.stats.FetchErrors, 1)
		log.Printf("ERROR %s: read: %v", src, err)
		return
	}
	recs, err := c.parse(src, body, time.Now().UTC())
	if err != nil {
		atomic.AddInt64(&c.stats.FetchErrors, 1)
		log.Printf("ERROR %s: parse: %v", src, err)
		return
	}
	atomic.AddInt64(&c.stats.Fetched, 1)
	for _, r := range recs {
		out <- r
	}
	log.Printf("INFO  %s: %d записей", src, len(recs))
}

// WriteBatches читает записи из канала и пишет JSON Lines пакетами: по достижении batchSize или раз в flushEvery.
// Пакетная запись снижает число системных вызовов записи. Возвращает число записей и пакетов.
func WriteBatches(in <-chan any, out io.Writer, batchSize int, flushEvery time.Duration) (written, batches int, err error) {
	if batchSize <= 0 {
		batchSize = 100
	}
	bw := bufio.NewWriterSize(out, 64<<10)
	enc := json.NewEncoder(bw)
	pending := 0

	flush := func() {
		if pending == 0 {
			return
		}
		if ferr := bw.Flush(); ferr != nil && err == nil {
			err = fmt.Errorf("flush: %w", ferr)
		}
		written += pending
		batches++
		pending = 0
	}

	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()
	for {
		select {
		case rec, ok := <-in:
			if !ok {
				flush() // канал закрыт: остаток буфера не теряем
				return written, batches, err
			}
			if eerr := enc.Encode(rec); eerr != nil && err == nil {
				err = fmt.Errorf("encode: %w", eerr)
				continue
			}
			pending++
			if pending >= batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}
