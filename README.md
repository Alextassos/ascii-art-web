# ASCII-Art-Web-Export

A web-based application built in **Go** that allows users to generate ASCII art from text and **export** the result into a downloadable file. This project focuses on handling HTTP data communication, file transfers, and server-side logic using only standard Go packages.

## 🚀 Features
- **ASCII Generation**: Convert text input into ASCII art using different banners (Standard, Shadow, Thinkertoy).
- **File Export**: A dedicated feature to download the generated ASCII art as a `.txt` file.
- **HTTP Header Compliance**: Proper implementation of mandatory headers for file transfer.
- **Error Handling**: Custom management of HTTP errors (400, 404, 500).

## 🛠️ Technical Requirements
Following the project's constraints, this application implements:

- **Language**: Go (Golang) using only **standard packages**.

- **Export Format**: Plain Text (`.txt`).

- **Permissions**: Exported data is handled with the correct **read/write** permissions for the user.

- **HTTP Protocol**: Use of specific headers to facilitate file downloads.

### Mandatory HTTP Headers

To ensure the browser handles the output as a downloadable file, the following headers are used:

- `Content-Type`: Set to `text/plain` to define the media type.

- `Content-Length`: Calculates the exact size of the ASCII art in bytes.

- `Content-Disposition`: Set to `attachment; filename="ascii-art.txt"` to trigger the download prompt.

## 📂 Structure

- `main.go`: The entry point of the server.

- `handlers/`: Logic for the ASCII generation and the export endpoint.

- `templates/`: HTML files containing the input form and the **Download** button.

## 💻 How to Run

1. **Clone the repository**:

   **bash**
```
   git clone <repository-url>
```

### Run the server:

**bash**
```
go run .

```
## Usage:
- Navigate to http://localhost:8080.

- Type your text and select a banner.

- Click Generate to see the result.

- Click the Export/Download button to save the result as a .txt file.

## 🛡️ Error Handling

- The server monitors and handles:

- 400 Bad Request: For invalid inputs or malformed requests.

- 404 Not Found: For requests to non-existent endpoints.

- 500 Internal Server Error: For server-side issues during generation or export.

### 📦 Allowed Packages

- This project strictly uses the Go Standard Library (e.g., net/http, os, io, strconv, html/template).