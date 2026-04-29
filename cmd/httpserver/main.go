package main

import (
	"crypto/sha256"
	"fmt"
	"httpfromtcp/internal/headers"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/server"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const port = 42069

func main() {
	server, err := server.Serve(port, myHandler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}

func myHandler(w *response.Writer, req *request.Request) {
	requestTarget := req.RequestLine.RequestTarget
	if strings.HasPrefix(requestTarget, "/httpbin/") {
		chunkHandler(w, req)
		return
	}
	switch requestTarget {
	case "/video":
		videoHandler(w, req)
	case "/yourproblem":
		body := []byte(`<html>
			<head>
				<title>400 Bad Request</title>
			</head>
			<body>
				<h1>Bad Request</h1>
				<p>Your request honestly kinda sucked.</p>
			</body>
			</html>`)
		w.WriteStatusLine(response.BadRequest)
		headers := response.GetDefaultHeaders(len(body))
		headers.Override("Content-Type", "text/html")
		w.WriteHeaders(headers)
		w.WriteBody(body)
	case "/myproblem":
		body := []byte(`<html>
			<head>
				<title>500 Internal Server Error</title>
			</head>
			<body>
				<h1>Internal Server Error</h1>
				<p>Okay, you know what? This one is on me.</p>
			</body>
			</html>`)
		w.WriteStatusLine(response.InternalServerError)
		headers := response.GetDefaultHeaders(len(body))
		headers.Override("Content-Type", "text/html")
		w.WriteHeaders(headers)
		w.WriteBody(body)
	default:
		body := []byte(`<html>
			<head>
				<title>200 OK</title>
			</head>
			<body>
				<h1>Success!</h1>
				<p>Your request was an absolute banger.</p>
			</body>
			</html>`)
		w.WriteStatusLine(response.Success)
		headers := response.GetDefaultHeaders(len(body))
		headers.Override("Content-Type", "text/html")
		w.WriteHeaders(headers)
		w.WriteBody(body)
	}
}

func chunkHandler(w *response.Writer, req *request.Request) {
	httpBinParams := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
	urlToHttpBin := fmt.Sprintf("https://httpbin.org/%s", httpBinParams)

	resp, err := http.Get(urlToHttpBin)
	if err != nil {
		fmt.Println("Error during get request to httpbin.org")
		return
	}
	defer resp.Body.Close()

	w.WriteStatusLine(response.Success)
	h := response.GetDefaultHeaders(0)
	h.Delete("Content-Length")
	h.Override("Transfer-Encoding", "chunked")
	h.Override("Content-Type", resp.Header.Get("Content-Type"))
	h.Override("Trailer", "X-Content-SHA256, X-Content-Length")
	w.WriteHeaders(h)
	buf := make([]byte, 1024)
	var fullData []byte
	for {
		n, err := resp.Body.Read(buf)

		if n > 0 {
			w.WriteChunkedBody(buf[:n])
			fullData = append(fullData, buf[:n]...)
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println("Error during reading data from http bin")
			break
		}
	}
	w.WriteChunkedBodyDone()
	hash := sha256.Sum256(fullData)
	trailers := headers.NewHeaders()
	trailers.Override("X-Content-SHA256", fmt.Sprintf("%x", hash))
	trailers.Override("X-Content-Length", fmt.Sprintf("%d", len(fullData)))
	w.WriteTrailers(trailers)
}

func videoHandler(w *response.Writer, _ *request.Request) {
	w.WriteStatusLine(response.Success)

	videoBytes, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		fmt.Println("Error during reading video file.")
		return
	}
	h := response.GetDefaultHeaders(len(videoBytes))
	h.Override("Content-Type", "video/mp4")
	w.WriteHeaders(h)

	w.Writer.Write(videoBytes)
}
