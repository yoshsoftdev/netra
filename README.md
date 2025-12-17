# Network Diagnostics Application

Fullstack application untuk melakukan diagnostik jaringan menggunakan Ping dan Traceroute.

## Struktur Project

```
hfd/
├── backend/          # Golang backend
│   ├── main.go
│   └── go.mod
└── frontend/        # Vite + React + TypeScript
    ├── src/
    │   ├── components/
    │   │   ├── Ping.tsx
    │   │   └── Traceroute.tsx
    │   ├── App.tsx
    │   ├── App.css
    │   ├── main.tsx
    │   └── index.css
    ├── package.json
    ├── vite.config.ts
    └── tsconfig.json
```

## Setup & Installation

### Development Mode

**Backend:**
```bash
cd backend
go mod tidy
go run main.go
```
Backend akan berjalan di `http://localhost:8080`

**Frontend (terminal baru):**
```bash
cd frontend
npm install  # atau pnpm install
npm run dev  # atau pnpm dev
```
Frontend akan berjalan di `http://localhost:5173` dengan proxy ke backend

### Production Build

Build frontend dan embed ke Go binary:

**Menggunakan script (default: amd64):**
```bash
# Build untuk Linux AMD64 (default)
./build.sh
# atau
./build.sh amd64

# Build untuk Linux ARM64
./build.sh arm64
```

**Menggunakan Make:**
```bash
# Build untuk Linux AMD64 (default)
make build
# atau
make build-amd64

# Build untuk Linux ARM64
make build-arm64

# Build untuk kedua platform
make build-all
```

**Manual:**
```bash
# Build frontend
cd frontend
npm install  # atau pnpm install
npm run build  # atau pnpm build

# Build Go dengan embedded frontend untuk Linux AMD64
cd ../backend
GOOS=linux GOARCH=amd64 go build -tags prod -o ../network-diagnostics-linux-amd64 .

# Build Go dengan embedded frontend untuk Linux ARM64
GOOS=linux GOARCH=arm64 go build -tags prod -o ../network-diagnostics-linux-arm64 .
```

Binary akan tersedia dengan nama:
- `./network-diagnostics-linux-amd64` (untuk AMD64)
- `./network-diagnostics-linux-arm64` (untuk ARM64)

Jalankan dengan:
```bash
./network-diagnostics-linux-amd64
# atau
./network-diagnostics-linux-arm64
```

Server akan berjalan di `http://localhost:8080` dengan frontend yang sudah di-embed.

## API Endpoints

### POST /api/ping

**Request:**
```json
{
  "target": "8.8.8.8",
  "count": 4,
  "timeout": 10
}
```

**Response:**
```json
{
  "sent": 4,
  "received": 4,
  "loss": 0.0,
  "min": 10.123,
  "avg": 12.456,
  "max": 15.789,
  "raw": "PING 8.8.8.8..."
}
```

### POST /api/traceroute

**Request:**
```json
{
  "target": "8.8.8.8"
}
```

**Response:**
```json
{
  "hops": [
    { "hop": 1, "ip": "192.168.1.1", "time_ms": 1.23 },
    { "hop": 2, "ip": "10.0.0.1", "time_ms": 5.67 }
  ],
  "raw": "traceroute to 8.8.8.8..."
}
```

## Fitur

- ✅ Ping Test dengan konfigurasi count dan timeout
- ✅ Traceroute Test
- ✅ UI modern dengan layout router-like
- ✅ Menampilkan hasil dalam format yang mudah dibaca
- ✅ Raw output untuk debugging
- ✅ Responsive design

## Build Scripts

- `build.sh` - Script untuk build production dengan opsi platform
- `Makefile` - Make commands untuk build dan development

**Build Script Usage:**
```bash
./build.sh [amd64|arm64]  # Default: amd64
```

**Make commands:**
- `make build` atau `make build-amd64` - Build production binary untuk Linux AMD64
- `make build-arm64` - Build production binary untuk Linux ARM64
- `make build-all` - Build untuk kedua platform (AMD64 dan ARM64)
- `make dev-backend` - Run backend untuk development
- `make install-frontend` - Install frontend dependencies
- `make clean` - Clean build artifacts
- `make run` - Run production binary (jika ada)

## Requirements

- Go 1.21+
- Node.js 18+ atau pnpm
- Linux OS (untuk ping dan traceroute commands)

