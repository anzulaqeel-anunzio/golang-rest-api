# Go (Golang) REST API Starter

A clean, idiomatic starter project for building RESTful APIs in Go, using the Gorilla Mux router.

## Features

-   **Gorilla Mux**: Powerful and flexible request router.
-   **JSON API**: Built-in support for JSON requests and responses.
-   **Structure**: Idiomatic Go project layout.
-   **Logging**: Basic request logging.

## Getting Started

1.  **Clone the repository**:
    ```bash
    git clone https://github.com/anunzio-international/go-api-starter.git
    cd go-api-starter
    ```

2.  **Initialize Module**:
    ```bash
    go mod download
    ```

3.  **Run the Server**:
    ```bash
    go run main.go
    ```
    Access the API at `http://localhost:8000`.

## Project Structure

```
├── main.go         # Entry point and server config
├── models.go       # Data structures
├── router.go       # Route definitions
├── handlers.go     # Route handlers
└── go.mod          # Go module definition
```

## API Endpoints

-   `GET /api/books` - Get all books
-   `GET /api/books/{id}` - Get a book by ID
-   `POST /api/books` - Create a new book
-   `PUT /api/books/{id}` - Update a book
-   `DELETE /api/books/{id}` - Delete a book

## Contact

Developed for Anunzio International by Anzul Aqeel.
Contact +971545822608 or +971585515742.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.


---
### 🔗 Part of the "Ultimate Utility Toolkit"
This tool is part of the **[Anunzio International Utility Toolkit](https://github.com/anzulaqeel-anunzio/ultimate-utility-toolkit)**.
Check out the full collection of **180+ developer tools, scripts, and templates** in the master repository.

Developed for Anunzio International by Anzul Aqeel.
