package main

import (
	"fmt"
	"log"
	"net"

	"github.com/gundamdouble00/http-from-tcp/internal/request"
)

const PORT = "42069"

func main() {
	listener, err := net.Listen("tcp", ":"+PORT)
	if err != nil {
		log.Fatalf("couldn't listen tcp: %v", err)
	}

	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}

		log.Println("connection accepted")
		req, err := request.RequestFromReader(conn)
		fmt.Println("Request line: ")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)
		fmt.Println("Headers:")
		for key, value := range req.Headers {
			fmt.Printf("- %v: %v\n", key, value)
		}
		fmt.Println("Body:\n")
		fmt.Printf("%s\n", req.Body)
		log.Println("connection closed")
	}
}
