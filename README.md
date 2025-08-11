# CutTheBS - A Simple URL Shortener

CutTheBS is a lightweight, self-hosted URL shortening service built with Go and Redis. It provides a simple web interface to shorten long URLs and a redirect mechanism to send users to the original destination.

---

## Features

* **Fast and Efficient:** Built with Go, a language known for its performance and concurrency.

* **Redis Integration:** Uses Redis for ultra-fast key-value storage of URL mappings.

* **Collision-Safe Key Generation:** Employs a robust strategy to ensure that each shortened URL is unique, preventing data corruption.

* **Simple Web UI:** A basic front-end to shorten URLs and view the result.

---

## Prerequisites

To run this project, you will need:

* **Go (1.18 or higher)**: The programming language used for the web server.

* **Docker**: To easily run a local Redis instance.

* A terminal and a web browser.

---

## Getting Started

### 1. Set up Redis with Docker

First, ensure you have a local Redis server running. The easiest way is to use Docker:

```bash
docker compose up -d
```

### 2. Project Setup

Save the provided Go code as `main.go` and the HTML code as `index.html` in the same directory.

### 3. Install Dependencies

In your project directory, initialize a Go module and install the Redis client library:

```bash
go mod init CutTheBS
go get [github.com/go-redis/redis/v8](https://github.com/go-redis/redis/v8)

```

### 4. Run the Application

Start the web server by running the following command:

```bash
go run main.go

```

The server will start on port `8080`. You should see a confirmation message in your terminal indicating a successful connection to Redis.

### 5. Usage

Open your web browser and navigate to `http://localhost:8080`. You can now enter a long URL into the form, and the application will provide a shortened link.

---

## Project Structure

* `main.go`: The core Go application that handles the web server, URL shortening logic, and Redis communication.

* `index.html`: The HTML file for the simple front-end form.

* `go.mod` and `go.sum`: Go module files for managing dependencies.

---

## How It Works

* The Go server listens for requests on port 8080.

* `homeHandler` serves the `index.html` page.

* `shortenHandler` takes a long URL from the form, generates a unique short key, and stores the key-value pair in Redis using the `SetNX` command to prevent collisions.

* `redirectHandler` intercepts requests for short URLs, looks up the corresponding long URL in Redis, and performs a permanent HTTP redirect (`301`).
