package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()
	buf := make([]byte, 8)
	for {
		_, err = file.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}

			log.Fatal(err)
		}
		fmt.Printf("read: %s\n", buf)
	}
}
