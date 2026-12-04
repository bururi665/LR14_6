// mockserver — локальные «интернет-магазины» для офлайн-запуска конвейера.
package main

import (
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

var shopFactor = map[string]float64{"alpha": 1.00, "beta": 0.94, "gamma": 1.07}

var catalog = []struct {
	SKU   string
	Name  string
	Price float64
}{
	{"KT-100", "Чайник электрический", 2490}, {"TS-200", "Тостер", 1990}, {"MX-300", "Миксер", 3290},
	{"BL-400", "Блендер", 4590}, {"MW-500", "Микроволновая печь", 8990}, {"VC-600", "Пылесос", 12990},
	{"IR-700", "Утюг", 2790}, {"HD-800", "Фен", 1590}, {"CF-900", "Кофеварка", 7490},
	{"RC-110", "Мультиварка", 5990}, {"JC-120", "Соковыжималка", 3890}, {"GR-130", "Гриль", 6790},
}

func seedFor(shop string) int64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%d", shop, time.Now().Unix()/15) // цены «плавают» раз в 15 с
	return int64(h.Sum64())
}

func catalogPage(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "shop" {
		http.NotFound(w, r)
		return
	}
	shop := parts[1]
	factor, ok := shopFactor[shop]
	if !ok {
		http.NotFound(w, r)
		return
	}
	rng := rand.New(rand.NewSource(seedFor(shop)))
	var sb strings.Builder
	sb.WriteString("<html><body><h1>Каталог " + shop + "</h1>")
	for _, p := range catalog {
		price := p.Price * factor * (0.95 + rng.Float64()*0.10)
		text := fmt.Sprintf("%.0f ₽", price)
		switch rng.Intn(12) {
		case 0:
			text = "—" // нет цены
		case 1:
			text = fmt.Sprintf("%.2f", price)
		case 2:
			text = "-" + text // мусор: отрицательная цена
		}
		fmt.Fprintf(&sb, `<div class="product" data-sku="%s"><span class="name">%s</span><span class="price">%s</span></div>`, p.SKU, p.Name, text)
		if rng.Intn(10) == 0 {
			// дубль карточки (баннер «похожие товары»)
			fmt.Fprintf(&sb, `<div class="product" data-sku="%s"><span class="name">%s</span><span class="price">%s</span></div>`, p.SKU, p.Name, text)
		}
	}
	sb.WriteString("</body></html>")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := w.Write([]byte(sb.String())); err != nil {
		log.Println("запись ответа:", err)
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8099", "адрес")
	flag.Parse()
	http.HandleFunc("/shop/", catalogPage)
	log.Println("mock-магазины на", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
