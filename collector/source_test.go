package main

import (
	"testing"
	"time"
)

const testPath = "/shop/alpha/catalog.html"
const testRecords = 3
const testBody = `<html><body>
<div class="product" data-sku="SKU-1"><span class="name">Чайник &quot;Мини&quot;</span><span class="price">1 299 ₽</span></div>
<div class="product" data-sku="SKU-2"><span class="name">Тостер</span><span class="price">2499,50</span></div>
<div class="product" data-sku="SKU-3"><span class="name">Миксер</span><span class="price">—</span></div>
</body></html>`

func TestParsePrice(t *testing.T) {
	cases := map[string]float64{"1 299 ₽": 1299, "2499,50": 2499.5, "1299.50 руб.": 1299.5, "&nbsp;990": 990}
	for in, want := range cases {
		got := parsePrice(in)
		if got == nil || *got != want {
			t.Errorf("%q: %v want %v", in, got, want)
		}
	}
	if parsePrice("—") != nil || parsePrice("") != nil {
		t.Error("нечисловая цена должна быть nil")
	}
}

func TestParseHTML(t *testing.T) {
	recs, err := parse("http://x/shop/alpha/catalog.html", []byte(testBody), time.Now())
	if err != nil || len(recs) != 3 {
		t.Fatalf("err=%v n=%d", err, len(recs))
	}
	r := recs[0].(PriceRecord)
	if r.Shop != "alpha" || r.SKU != "SKU-1" || r.Name != `Чайник "Мини"` || r.Price == nil || *r.Price != 1299 {
		t.Fatalf("%+v", r)
	}
	if recs[2].(PriceRecord).Price != nil {
		t.Fatal("цена-прочерк должна быть nil")
	}
}

func TestParseNoProducts(t *testing.T) {
	if _, err := parse("http://x/shop/a/catalog.html", []byte("<html></html>"), time.Now()); err == nil {
		t.Fatal("ожидалась ошибка")
	}
}
