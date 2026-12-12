package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()
	currentLine := ""
	buf := make([]byte, 8)
	for {
		n, err := file.Read(buf)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			log.Fatal(err)
		}
		currentLine += string(buf[:n])
		parts := strings.Split(currentLine, "\n")
		if len(parts) == 1 {
			continue
		}
		for i := 0; i < len(parts)-1; i++ {
			fmt.Printf("read: %s\n", parts[i])
		}
		currentLine = parts[len(parts)-1]
	}
	if len(currentLine) != 0 {
		fmt.Printf("read: %s\n", currentLine)
	}
}
