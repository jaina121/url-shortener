# 🔗 URL Shortener (Go + SQLite)

## Student Joodonbek kyzy Jainagyl


A simple URL shortener service built in Go.  
It converts long URLs into short codes and redirects users to the original links.

---

## 🚀 Features

- Shorten long URLs
- Redirect using short code
- Persistent storage using SQLite
- Simple REST API
- Lightweight and fast

---

## 🧠 Tech Stack

- Go (Golang)
- SQLite (via modernc driver)
- Net/http (standard library)

---

## 📦 API Endpoints

### ➕ Create Short URL

**POST** `/shorten`

#### Request:
```json
{
  "url": "https://google.com"
}