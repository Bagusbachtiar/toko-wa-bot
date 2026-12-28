package main

import (
	"fmt"
	"strconv"
	"strings"
)

// formatRupiah turns 45000 into "45.000"
func formatRupiah(amount int) string {
	s := strconv.Itoa(amount)
	if len(s) <= 3 {
		return s
	}

	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, ".")
}

// FormatHargaReply builds the WhatsApp reply for "harga <produk>"
func FormatHargaReply(keyword string, items []ProdukItem) string {
	if len(items) == 0 {
		return fmt.Sprintf("❌ Produk *%s* tidak ditemukan.", keyword)
	}

	var b strings.Builder
	currentProduk := ""

	for _, item := range items {
		if item.NamaProduk != currentProduk {
			if currentProduk != "" {
				b.WriteString("\n")
			}
			currentProduk = item.NamaProduk
			fmt.Fprintf(&b, "💰 *Harga: %s*\n", currentProduk)
		}
		fmt.Fprintf(&b, "• %s — Rp %s\n", item.NamaTipe, formatRupiah(item.Harga))
	}

	return strings.TrimSpace(b.String())
}

// FormatStockReply builds the WhatsApp reply for "stock <produk>"
func FormatStockReply(keyword string, items []ProdukItem) string {
	if len(items) == 0 {
		return fmt.Sprintf("❌ Produk *%s* tidak ditemukan.", keyword)
	}

	var b strings.Builder
	currentProduk := ""

	for _, item := range items {
		if item.NamaProduk != currentProduk {
			if currentProduk != "" {
				b.WriteString("\n")
			}
			currentProduk = item.NamaProduk
			fmt.Fprintf(&b, "📦 *Stok: %s*\n", currentProduk)
		}
		if item.Jumlah <= 0 {
			fmt.Fprintf(&b, "• %s — 0 pcs (Habis)\n", item.NamaTipe)
		} else {
			fmt.Fprintf(&b, "• %s — %d pcs\n", item.NamaTipe, item.Jumlah)
		}
	}

	return strings.TrimSpace(b.String())
}
