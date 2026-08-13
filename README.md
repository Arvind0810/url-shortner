# Linkly - Go URL Shortener

Linkly is a fast, lightweight, and stylish URL shortener built entirely with Go and Vanilla web technologies. It features a modern, premium UI with dark mode, glassmorphism, and responsive micro-animations.

## 🚀 Features

- **Blazing Fast API**: Built with Go's native `net/http` router (Go 1.22+).
- **Embedded Database**: Uses SQLite via GORM, so there's no need to set up a separate database server.
- **Premium User Interface**: A beautifully designed frontend template with dark mode, gradients, and micro-animations, rendered right from the Go server.
- **AJAX Form Submissions**: Seamlessly shorten links without page reloads using the native JavaScript `fetch` API.

## 🛠 Tech Stack

**Backend:**
- [Go](https://go.dev/)
- [GORM](https://gorm.io/) (Object Relational Mapping)
- [go-sqlite3](https://github.com/mattn/go-sqlite3) (SQLite Driver)

**Frontend:**
- HTML5 & CSS3 (Vanilla)
- Vanilla JavaScript
- Google Fonts (Inter)

## 📁 Project Structure

```text
url-shortner/
├── main.go               # Application entry point and router setup
├── controllers/          # HTTP handlers (logic for handling requests)
├── db/                   # Database connection and config
├── model/                # GORM Data models
├── service/              # Core business logic (e.g., unique key generation)
├── templates/            # HTML views/templates
├── go.mod                # Go module definition
└── go.sum                # Go dependencies
```

## 🏁 Getting Started

### Prerequisites

- Go (1.22 or higher recommended to support native HTTP multiplexer pattern matching)
- GCC (required by `go-sqlite3` driver)

### Installation

1. **Clone the repository:**
   ```bash
   git clone git@github.com:Arvind0810/url-shortner.git
   cd url-shortner
   ```

2. **Download dependencies:**
   ```bash
   go mod download
   ```

3. **Run the server:**
   ```bash
   go run main.go
   ```

4. **Access the application:**
   Open your browser and navigate to `http://localhost:8080` (or whichever port your server binds to).

## 📡 API Reference

- `GET /`: Serves the HTML frontend interface.
- `GET /{slug}`: Redirects the user to the original URL if a matching shortened key exists.
- `GET /get-urls`: Returns a JSON array of all previously shortened URLs in the database.
- `POST /create-url`: Accepts a JSON payload `{"Url": "https://..."}` and returns the newly generated short URL data.

## 🤝 Contributing

Contributions, issues, and feature requests are welcome! Feel free to check the issues page.
