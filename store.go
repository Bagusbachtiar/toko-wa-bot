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

