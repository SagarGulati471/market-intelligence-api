

# Initial Strucutre of the project
```text
market-intelligence-api/
│
├── cmd/
│   └── server/
│       └── main.go          ← the entry point. go run ./cmd/server
│
├── internal/
│   ├── config/
│   │   └── config.go        ← reads PORT, DATABASE_URL from environment
│   │
│   ├── db/
│   │   └── pool.go          ← creates the PostgreSQL connection pool
│   │
│   ├── models/
│   │   └── models.go        ← Go structs that represent your DB rows
│   │
│   └── handlers/
│       ├── handler.go        ← wires up all HTTP routes
│       ├── health.go         ← GET /health
│       ├── signals.go        ← GET /signals/{symbol}/latest and /history
│       ├── candles.go        ← GET /candles/{symbol}
│       └── portfolio.go      ← GET /portfolio/summary
│
├── .env
├── .env.example
├── go.mod
└── go.sum                   ← auto-generated, never edit manually
```




 go mod init 
