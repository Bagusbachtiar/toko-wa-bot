Toko Rizki — WhatsApp Inventory & Billing Lookup Bot (toko-wa-bot)

A lightweight, high-speed Go microservice integrated with the Meta WhatsApp Cloud API and Neon Serverless PostgreSQL. It extends the Toko Rizki sales & inventory system by allowing store owners and sales reps to query live product prices (harga), variant stock levels (stock), and invoice notes (tagihan) directly via WhatsApp messages—without opening the web dashboard.

Key Features

• Natural Keyword Commands (Zero LLM Latency):
	• harga <produk> — Lists all product variants (nama_tipe) and formatted Rupiah prices (Rp) matching the product name.
	• stock <produk> — Lists remaining warehouse stock (jumlah) per variant, flagging out-of-stock (0 pcs (Habis)) items.
	• tagihan <produk> — Retrieves the 10 most recent billing records (Tagihan), joined with product (Produk) and sales rep (Sales) records, including dates and payment notes.
• Asynchronous Webhook Processing: Immediately acknowledges Meta POST /webhook requests with 200 OK and processes PostgreSQL queries + outbound WhatsApp replies in a background goroutine with context.WithTimeout.
• Webhook Idempotency & Rate-Limiting: Deduplicates incoming Meta message IDs (wamid) using a mutex-protected map (sync.Mutex) and enforces a per-phone cooldown to prevent duplicate replies during webhook retries or burst spam.
• Phone Number Access Control: Restricts queries to authorized owner/team WhatsApp numbers via environment configuration.
• Table-Driven Unit Tests: Includes go test coverage (parser_test.go) validating command parsing, case normalization, whitespace cleanup, and sentinel error handling (errors.Is).

Architecture & Tech Stack

Show Code
Download diagram SVG

Layer	Technology
Language & HTTP
	Go (net/http standard library, sync, context)
Database Driver
	PostgreSQL (github.com/jackc/pgx/v5/pgxpool)
Messaging API
	Meta WhatsApp Cloud API (Graph API v21.0)
Testing
	Go testing package (Table-Driven Subtests)


Project Structure

Show Code
Download diagram SVG

Getting Started


1. Clone & Install Dependencies

bash
git clone https://github.com/Bagusbachtiar/toko-wa-bot.git
cd toko-wa-bot
go mod tidy
Use code with caution.

2. Configure Environment Variables

Copy .env.example to .env and fill in your credentials:
bash
cp .env.example .env
Use code with caution.
env
DATABASE_URL=postgresql://user:password@host/dbname?sslmode=require
OWNER_PHONE=628123456789
WHATSAPP_VERIFY_TOKEN=your-webhook-verify-token
WHATSAPP_PHONE_ID=your-meta-phone-number-id
WHATSAPP_ACCESS_TOKEN=your-meta-graph-api-token
Use code with caution.

3. Run Unit Tests & Start Server

bash
# Run table-driven unit tests
go test -v .

# Start the HTTP webhook server on :8080
go run .
Use code with caution.

4. Local Testing (Without Meta Webhook)

You can test database queries locally via POST /test-chat:
bash
curl -X POST http://localhost:8080/test-chat \
  -H "Content-Type: application/json" \
  -d '{"message": "harga inoac"}'
Use code with caution.

License

MIT