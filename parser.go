package main

import (
	"errors"
	"strings"
)

var (
	ErrEmptyCommand   = errors.New("pesan kosong")
	ErrUnknownCommand = errors.New("perintah tidak dikenal. Gunakan: harga <item>, stock <item>, atau tagihan <item>")
	ErrMissingKeyword = errors.New("nama item harus diisi. Contoh: harga kertas a4")
)

type ParsedCommand struct {
	Action  string // "harga", "stock", or "tagihan"
	Keyword string // e.g. "kertas a4"
}

// ParseMessage splits raw WhatsApp text into an Actasion and Keyword.
func ParseMessage(rawText string) (ParsedCommand, error) {
	// 1. Trim extra spaces & lowercase everything ("  HARGA   Kertas A4 " -> "harga kertas a4")
	cleaned := strings.TrimSpace(strings.ToLower(rawText))
	if cleaned == "" {
		return ParsedCommand{}, ErrEmptyCommand
	}

	// 2. Split by whitespace into words
	words := strings.Fields(cleaned)
	action := words[0]

	// 3. Validate allowed commands using switch
	switch action {
	case "harga", "stock", "tagihan":
		if len(words) < 2 {
			return ParsedCommand{}, ErrMissingKeyword
		}
		// Join remaining words back together ("kertas", "a4" -> "kertas a4")
		keyword := strings.Join(words[1:], " ")
		return ParsedCommand{
			Action:  action,
			Keyword: keyword,
		}, nil

	default:
		return ParsedCommand{}, ErrUnknownCommand
	}
}
