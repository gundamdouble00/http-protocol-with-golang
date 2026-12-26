package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gundamdouble00/http-from-tcp/internal/headers"
	"github.com/gundamdouble00/http-from-tcp/internal/request"
	"github.com/gundamdouble00/http-from-tcp/internal/response"
	"github.com/gundamdouble00/http-from-tcp/internal/server"
)

const port = 42069

func writeToResponse(w *response.Writer, h headers.Headers, code response.StatusCode, htmlText string) {
	var err error
	h.Set("content-type", "text/html")
	h.Set("content-length", fmt.Sprintf("%d", len(htmlText)))
	if err = w.WriteStatusLine(code); err != nil {
		log.Print(err)
		return
	}

	if err = w.WriteHeaders(h); err != nil {
		log.Print(err)
		return
	}

	if _, err = w.WriteBody([]byte(htmlText)); err != nil {
		log.Print(err)
	}
}

func proxyHandler(w *response.Writer, reqTarget string, h headers.Headers) {
	resp, err := http.Get(reqTarget)
	if err != nil {
		log.Printf("couldn't send request: %v", err)
		return
	}

	defer resp.Body.Close()
	h.Set("Transfer-Encoding", "chunked")
	if err := w.WriteStatusLine(response.OK); err != nil {
		log.Print(err)
		return
	}

	if err = w.WriteHeaders(h); err != nil {
		log.Print(err)
		return
	}

	buff := make([]byte, 1024)
	for {
		n, err := resp.Body.Read(buff)
		if n > 0 {
			log.Printf("n: %d", n)
			if _, werr := w.WriteChunkedBody(buff[:n]); werr != nil {
				log.Print(err)
				return
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			log.Printf("couldn't read body: %v", err)
			return
		}
	}

	if _, err := w.WriteChunkedBodyDone(); err != nil {
		log.Print(err)
	}
}

func handler(w *response.Writer, req *request.Request) {
	h := headers.NewHeaders()
	reqTarget := req.RequestLine.RequestTarget
	if strings.HasPrefix(reqTarget, "/httpbin") {
		reqTarget = "/httpbin"
	}
	switch reqTarget {
	case "/yourproblem":
		htmlText := `<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`
		writeToResponse(w, h, response.BadRequest, htmlText)

	case "/myproblem":
		htmlText := `<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`
		writeToResponse(w, h, response.InternalServerError, htmlText)

	case "/httpbin":
		suffix := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
		httpbin := fmt.Sprintf("https://httpbingo.org/%s", suffix)
		proxyHandler(w, httpbin, h)

	default:
		htmlText := `<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`
		writeToResponse(w, h, response.OK, htmlText)
	}
}

func main() {
	server, err := server.Serve(port, handler)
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
