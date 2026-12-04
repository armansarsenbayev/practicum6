# go-bookstore-api

A REST API for a bookstore written in Go with [Gin](https://github.com/gin-gonic/gin):
books, authors and categories, with filtering by category and pagination.

Data is kept in memory, so it resets when the server restarts.

## Run

```bash
go run .        # http://localhost:8080
```

Requires Go 1.26+.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| GET | `/books` | List books. Query: `category_id`, `page` (default 1), `limit` (default 10) |
| GET | `/books/:id` | Get one book |
| POST | `/books` | Create a book |
| PUT | `/books/:id` | Replace a book |
| DELETE | `/books/:id` | Delete a book |
| GET | `/authors` | List authors |
| POST | `/authors` | Create an author |
| GET | `/categories` | List categories |
| POST | `/categories` | Create a category |

## Example

```bash
curl -X POST localhost:8080/categories -H 'Content-Type: application/json' -d '{"name":"Fiction"}'
curl -X POST localhost:8080/authors    -H 'Content-Type: application/json' -d '{"name":"Abai Kunanbayev"}'
curl -X POST localhost:8080/books      -H 'Content-Type: application/json' \
     -d '{"title":"Book of Words","author_id":1,"category_id":1,"price":4500}'
curl 'localhost:8080/books?category_id=1&page=1&limit=5'
```

## Data model

| Model | Fields |
| --- | --- |
| Book | `id`, `title`, `author_id`, `category_id`, `price` |
| Author | `id`, `name` |
| Category | `id`, `name` |

## Project layout

```
main.go        routes
handlers/      request handlers for books, authors and categories
models/        structs
```
