package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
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
		linesCh := getLinesChannel(conn)
		for line := range linesCh {
			fmt.Println(line)
		}
		log.Println("connection closed")
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)
	go func() {
		defer f.Close()
		defer close(ch)
		currentLine := ""
		buf := make([]byte, 8)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				parts := strings.Split(string(buf[:n]), "\n")
				for i := 0; i < len(parts)-1; i++ {
					ch <- currentLine + parts[i]
					currentLine = ""
				}
				currentLine += parts[len(parts)-1]
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					log.Print(err)
				}
				break
			}
		}
		if len(currentLine) != 0 {
			ch <- currentLine
		}
	}()
	return ch
}
