package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gundamdouble00/http-from-tcp/internal/headers"
	"github.com/gundamdouble00/http-from-tcp/internal/request"
	"github.com/gundamdouble00/http-from-tcp/internal/response"
	"github.com/gundamdouble00/http-from-tcp/internal/server"
)

const port = 42069

func writeToResponse(w *response.Writer, h headers.Headers, code response.StatusCode, htmlText string) {
	var err error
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

func handler(w *response.Writer, req *request.Request) {
	h := headers.NewHeaders()
	h.Set("content-type", "text/html")

	switch req.RequestLine.RequestTarget {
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
