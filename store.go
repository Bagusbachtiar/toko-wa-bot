package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	db *pgxpool.Pool
}

// ProdukItem holds the joined row from "Produk" and "Stok"
type ProdukItem struct {
	NamaProduk string
	NamaTipe   string
	Jumlah     int
	Harga      int
}

type TagihanItem struct {
	NamaProduk string
	NamaSales  string
	Tagihan    string
	Notes      string
	Tanggal    time.Time
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// SearchProduk finds all variants (nama_tipe) belonging to matching Produk.nama
func (s *Store) SearchProduk(ctx context.Context, keyword string) ([]ProdukItem, error) {
	query := `
		SELECT p.nama, st.nama_tipe, st.jumlah, st.harga
		FROM "Stok" st
		JOIN "Produk" p ON st.produk_id = p.id
		WHERE p.nama ILIKE '%' || $1 || '%'
		ORDER BY p.nama ASC, st.nama_tipe ASC
	`

	rows, err := s.db.Query(ctx, query, keyword)
	if err != nil {
		return nil, fmt.Errorf("query produk failed: %w", err)
	}
	defer rows.Close()

	items := []ProdukItem{}
	for rows.Next() {
		var item ProdukItem
		if err := rows.Scan(&item.NamaProduk, &item.NamaTipe, &item.Jumlah, &item.Harga); err != nil {
			return nil, fmt.Errorf("scan produk row failed: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// SearchTagihan finds recent invoice/billing records matching Produk.nama
func (s *Store) SearchTagihan(ctx context.Context, keyword string) ([]TagihanItem, error) {
	query := `
		SELECT p.nama, sal.sales, t.tagihan, COALESCE(NULLIF(t.notes, ''), '-'), t.tanggal
		FROM "Tagihan" t
		JOIN "Produk" p ON t.produk_id = p.id
		JOIN "Sales" sal ON t.sales_id = sal.id
		WHERE p.nama ILIKE '%' || $1 || '%'
		ORDER BY t.tanggal DESC
		LIMIT 10
	`

	rows, err := s.db.Query(ctx, query, keyword)
	if err != nil {
		return nil, fmt.Errorf("query tagihan failed: %w", err)
	}
	defer rows.Close()

	items := []TagihanItem{}
	for rows.Next() {
		var item TagihanItem
		if err := rows.Scan(&item.NamaProduk, &item.NamaSales, &item.Tagihan, &item.Notes, &item.Tanggal); err != nil {
			return nil, fmt.Errorf("scan tagihan row failed: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}
