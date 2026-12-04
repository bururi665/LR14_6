package main

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const datasetName = "prices"

var defaultSources = []string{
	"http://127.0.0.1:8099/shop/alpha/catalog.html",
	"http://127.0.0.1:8099/shop/beta/catalog.html",
	"http://127.0.0.1:8099/shop/gamma/catalog.html",
}

type PriceRecord struct {
	Shop        string   `json:"shop"`
	SKU         string   `json:"sku"`
	Name        string   `json:"name"`
	Price       *float64 `json:"price"` // null, если цену не удалось разобрать
	CollectedAt string   `json:"collected_at"`
}

var productRe = regexp.MustCompile(`(?s)<div class="product"[^>]*data-sku="([^"]*)"[^>]*>\s*<span class="name">(.*?)</span>\s*<span class="price">(.*?)</span>`)

// parsePrice: "1 299 ₽", "1299,50", "1299.50 руб." -> число.
func parsePrice(s string) *float64 {
	var b strings.Builder
	for _, r := range html.UnescapeString(s) {
		switch {
		case r >= '0' && r <= '9', r == '.':
			b.WriteRune(r)
		case r == ',':
			b.WriteRune('.')
		}
	}
	v, err := strconv.ParseFloat(strings.Trim(b.String(), "."), 64) // «руб.» оставляет точку в конце
	if err != nil {
		return nil
	}
	return &v
}

func shopFromURL(src string) string {
	u, err := url.Parse(src)
	if err != nil {
		return src
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) >= 2 && parts[0] == "shop" {
		return parts[1]
	}
	return u.Host
}

// parse вытаскивает карточки товаров из HTML.
func parse(source string, body []byte, now time.Time) ([]any, error) {
	matches := productRe.FindAllSubmatch(body, -1)
	if matches == nil {
		return nil, fmt.Errorf("в %s не найдено ни одной карточки товара", source)
	}
	shop := shopFromURL(source)
	out := make([]any, 0, len(matches))
	for _, m := range matches {
		out = append(out, PriceRecord{
			Shop:        shop,
			SKU:         strings.TrimSpace(string(m[1])),
			Name:        strings.TrimSpace(html.UnescapeString(string(m[2]))),
			Price:       parsePrice(string(m[3])),
			CollectedAt: now.Format(time.RFC3339),
		})
	}
	return out, nil
}
