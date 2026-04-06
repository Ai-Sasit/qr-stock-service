# QR Stock Service

A full-stack web application for managing product inventory using QR codes. Built with **Vue 3** (frontend) + **Go Fiber** (backend) + **SQLite3** (database).

## 🎯 Features

- ✅ Product management (CRUD operations)
- ✅ QR code generation and display
- ✅ Real-time product code validation (30-character alphanumeric)
- ✅ Request tracking with unique IDs
- ✅ Structured logging with request tags
- ✅ Live reload development environment
- ✅ Responsive UI with PrimeVue components

## 📁 Project Structure

```
vue-go-sqlite/
├── backend/               # Go Fiber API server
│   ├── main.go           # Server entry point
│   ├── go.mod            # Go dependencies
│   ├── .env              # Environment variables
│   ├── .env.example      # Example environment file
│   ├── .air.toml         # Air live reload config
│   └── src/
│       ├── routes.go     # Route definitions
│       ├── database/     # Database connection & migration
│       ├── controllers/  # Business logic (ProductController)
│       ├── models/       # Data structures
│       ├── interfaces/   # Request types
│       ├── middlewares/  # Request middlewares (Timer, etc)
│       └── utils/        # Utilities (Logger, DateUtil, ResponseUtil)
│
├── frontend/             # Vue 3 + Vite application
│   ├── package.json      # npm dependencies
│   ├── vite.config.js    # Vite build config
│   ├── .env              # Environment variables
│   ├── .env.example      # Example environment file
│   ├── index.html        # HTML entry
│   └── src/
│       ├── main.js       # Vue app bootstrap
│       ├── App.vue       # Root component
│       ├── views/        # Page components (LandingPage)
│       ├── components/   # Reusable components (QRModal, LoadingOverlay)
│       ├── plugins/      # Global plugins (api, axios, alert, toast)
│       ├── stores/       # Pinia state management
│       ├── router/       # Vue Router config
│       ├── themes/       # SCSS global styles
│       └── assets/       # Images, fonts, etc
│
└── .gitignore            # Git ignore rules
```

## 🚀 Getting Started

### Prerequisites

- **Go 1.25+** – Download from [golang.org](https://golang.org)
- **Node.js 18+** – Download from [nodejs.org](https://nodejs.org)
- **Bun** (optional) – faster npm alternative: `npm install -g bun`

### Installation

#### 1. Clone the repository

```bash
git clone <repository-url>
cd vue-go-sqlite
```

#### 2. Backend Setup

```bash
cd backend

# Install Go dependencies
go mod download

# Copy environment file
cp .env.example .env

# Install Air for live reload (optional)
go install github.com/cosmtrek/air@latest
```

#### 3. Frontend Setup

```bash
cd frontend

# Install dependencies
npm install
# or
bun install

# Copy environment file
cp .env.example .env
```

## 🏃 Running the Application

### Development Mode

**Terminal 1 – Backend (with live reload):**

```bash
cd backend
air
```

The backend starts on `http://localhost:8080`

**Terminal 2 – Frontend (with Vite dev server):**

```bash
cd frontend
npm run dev
# or
bun run dev
```

The frontend starts on `http://localhost:5173`

### Production Build

**Build frontend:**

```bash
cd frontend
npm run build
```

Output is in `frontend/dist/`

**Run backend in production:**

```bash
cd backend
go build -o qr-stock-service .
./qr-stock-service
```

Visit `http://localhost:8080` – the backend serves the built Vue app.

## 📋 API Endpoints

All API endpoints are prefixed with `/api/v1`

### Products

| Method   | Endpoint        | Description         |
| -------- | --------------- | ------------------- |
| `GET`    | `/products`     | Fetch all products  |
| `GET`    | `/products/:id` | Fetch product by ID |
| `POST`   | `/products`     | Create new product  |
| `DELETE` | `/products/:id` | Delete product      |

#### Request/Response Examples

**GET /api/v1/products**

Response:

```json
{
  "status": "ok",
  "message": "Products fetched",
  "data": [
    {
      "id": 1,
      "code": "ABCXYZ123456789ABCXYZ123456789"
    }
  ]
}
```

**POST /api/v1/products**

Request:

```json
{
  "code": "ABCXYZ123456789ABCXYZ123456789"
}
```

Response:

```json
{
  "status": "ok",
  "message": "Product created",
  "data": {
    "id": 1,
    "code": "ABCXYZ123456789ABCXYZ123456789"
  }
}
```

## 🗄️ Database

SQLite3 database (`data.db`) is automatically created on first run.

**Products Table:**

```sql
CREATE TABLE products (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE
);
```

## 🔧 Environment Variables

### Backend (`.env`)

```env
# Server
GO_ENV=development
PORT=8080
VERSION=1.0.0
DEBUG_MODE=true

# Database
DB_PATH=data.db
```

### Frontend (`.env`)

```env
VITE_API_BASE_URL=http://localhost:8080
```

## 📝 Request Logging

The backend logs all requests with unique IDs:

```
[REQUEST-ID] (PRC-01) GET /api/v1/products - 200 OK (12.34 ms)
[REQUEST-ID] (PRC-03) POST /api/v1/products - 201 Created (45.67 ms)
```

Logs are stored in `backend/logs/` directory.

## 🛠️ Development Tools

### Air Configuration (`.air.toml`)

Live reload for Go:

- Watches `.go` files only
- Debounce: 500ms
- Excludes: `vendor/`, `tmp/`, `logs/`
- Auto-restart on save

### Scripts (Frontend)

```bash
npm run dev      # Start dev server (Vite)
npm run build    # Build production dist/
npm run preview  # Preview production build
npm run lint     # Linting (if configured)
```

## 📦 Dependencies

### Backend

- `github.com/gofiber/fiber/v3` – Web framework
- `github.com/mattn/go-sqlite3` – SQLite driver
- `github.com/joho/godotenv` – Environment variables
- `github.com/go-playground/validator/v10` – Input validation

### Frontend

- `vue@3` – UI framework
- `vite` – Build tool
- `vue-router` – Routing
- `pinia` – State management
- `axios` – HTTP client
- `primevue` – UI components
- `qr-code` – QR code generation

## 🤝 Contributing

1. Create a feature branch: `git checkout -b feature/your-feature`
2. Commit changes: `git commit -m 'Add feature'`
3. Push to branch: `git push origin feature/your-feature`
4. Open a Pull Request

## 📄 License

MIT – See LICENSE file

## ❓ Troubleshooting

### Backend won't start

- Check port 8080 is free: `netstat -an | grep 8080`
- Verify Go is installed: `go version`
- Check `.env` DATABASE path is writable

### Frontend can't reach API

- Ensure backend is running on `http://localhost:8080`
- Check `VITE_API_BASE_URL` in `.env`
- Verify CORS is enabled in `src/routes.go`

### Air live reload not working

- Install Air: `go install github.com/cosmtrek/air@latest`
- Check `.air.toml` configuration
- Verify file is in excluded patterns

## 📞 Support

For issues or questions, please open an issue on the repository.
