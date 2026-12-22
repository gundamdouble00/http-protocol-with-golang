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
		reqCh, err := request.RequestFromReader(conn)
		fmt.Println("Request line: ")
		fmt.Printf("- Method: %s\n", reqCh.RequestLine.Method)
		fmt.Printf("- Target: %s\n", reqCh.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", reqCh.RequestLine.HttpVersion)
		log.Println("connection closed")
	}
}
