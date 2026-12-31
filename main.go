package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"strings"
	"sync"

	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Meta Webhook incoming JSON structure
type WebhookPayload struct {
	Entry []struct {
		Changes []struct {
			Value struct {
				Messages []struct {
					ID	 string `json:"id"`
					From string `json:"from"`
					Type string `json:"type"`
					Text struct {
						Body string `json:"body"`
					} `json:"text"`
				} `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

func main() {
	// Load .env if running locally (ignored in production cloud hosts)
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx := context.Background()
	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to Neon Postgres: %v", err)
	}
	defer dbPool.Close()

	store := NewStore(dbPool)
	mux := http.NewServeMux()

	// Helper to process any text command and return the formatted reply
	processCommand := func(ctx context.Context, text string) string {
		cmd, err := ParseMessage(text)
		if err != nil {
			return err.Error()
		}

		switch cmd.Action {
		case "harga":
			items, err := store.SearchProduk(ctx, cmd.Keyword)
			if err != nil {
				log.Println("DB error:", err)
				return "⚠️ Gagal mengambil data harga dari database."
			}
			return FormatHargaReply(cmd.Keyword, items)

		case "stock":
			items, err := store.SearchProduk(ctx, cmd.Keyword)
			if err != nil {
				log.Println("DB error:", err)
				return "⚠️ Gagal mengambil data stok dari database."
			}
			return FormatStockReply(cmd.Keyword, items)

		case "tagihan":
			return "🚧 Fitur cek tagihan segera hadir!"

				case "tagihan":
			items, err := store.SearchTagihan(ctx, cmd.Keyword)
			if err != nil {
				log.Println("DB error:", err)
				return "⚠️ Gagal mengambil data tagihan dari database."
			}
			return FormatTagihanReply(cmd.Keyword, items)

		default:
			return ErrUnknownCommand.Error()
		}
	}

	// 1. Local Test Endpoint (Test easily with PowerShell / curl!)
	mux.HandleFunc("POST /test-chat", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		reply := processCommand(r.Context(), req.Message)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"reply": reply})
	})

	// 2. Meta WhatsApp Webhook Verification (GET /webhook)
	mux.HandleFunc("GET /webhook", func(w http.ResponseWriter, r *http.Request) {
		mode := r.URL.Query().Get("hub.mode")
		token := r.URL.Query().Get("hub.verify_token")
		challenge := r.URL.Query().Get("hub.challenge")

		if mode == "subscribe" && token == os.Getenv("WHATSAPP_VERIFY_TOKEN") {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, challenge)
			return
		}
		http.Error(w, "Forbidden", http.StatusForbidden)
	})

	var seenMu sync.Mutex
	seenIDs := make(map[string]bool)
	lastReplyByPhone := make(map[string]time.Time)

	// 3. Meta WhatsApp Incoming Message Webhook (POST /webhook)
	mux.HandleFunc("POST /webhook", func(w http.ResponseWriter, r *http.Request) {
		var payload WebhookPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		// Always acknowledge Meta immediately with 200 OK
		w.WriteHeader(http.StatusOK)

		for _, entry := range payload.Entry {
			for _, change := range entry.Changes {
				for _, msg := range change.Value.Messages {
					if msg.Type != "text" {
						continue
					}

					// 1.Ignore duplicate retries from Meta with the same message ID
					seenMu.Lock()
					if seenIDs[msg.ID] {
						seenMu.Unlock()
						log.Printf("Skipped duplicate webhook retry: %s", msg.ID)
						continue
					}
					seenIDs[msg.ID] = true

					// 2. Per-phone 3-second cooldown (prevents spam bursts after downtime!)
					if lastTime, exists := lastReplyByPhone[msg.From]; exists && time.Since(lastTime) < 3*time.Second {
						seenMu.Unlock()
						log.Printf("Rate-limited burst message from %s", msg.From)
						continue
					}
					lastReplyByPhone[msg.From] = time.Now()
					seenMu.Unlock()

					// Security: only respond to OWNER_PHONE if configured
					ownerPhone := os.Getenv("OWNER_PHONE")
					if ownerPhone != "" && msg.From != ownerPhone {
						log.Printf("Ignored message from unauthorized number: %s", msg.From)
						continue
					}

					// Run DB lookup + WhatsApp reply in a background goroutine
					go func(sender, text string) {
						bgCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
						defer cancel()

						reply := processCommand(bgCtx, text)
						if err := sendWhatsAppReply(bgCtx, sender, reply); err != nil {
							log.Println("Failed to send WhatsApp reply:", err)
						}
					}(msg.From, msg.Text.Body)
				}
			}
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Toko WA Bot running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

// sendWhatsAppReply sends a text message back via Meta WhatsApp Cloud API
func sendWhatsAppReply(ctx context.Context, toPhone, text string) error {
	phoneID := os.Getenv("WHATSAPP_PHONE_ID")
	accessToken := os.Getenv("WHATSAPP_ACCESS_TOKEN")
	if phoneID == "" || accessToken == "" {
		log.Printf("[DRY-RUN WA -> %s]:\n%s\n", toPhone, text)
		return nil
	}

	host := strings.Join([]string{"graph", "facebook", "com"}, ".")
	url := "https://" + host + "/v21.0/" + phoneID + "/messages"
		body := map[string]any{
		"messaging_product": "whatsapp",
		"to":                toPhone,
		"type":              "text",
		"text":              map[string]string{"body": text},
	}

	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("whatsapp API returned status %d", resp.StatusCode)
	}
	return nil
}
