package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	fl, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("Error reading file", err)
	}

	lines := getLinesChannel(fl)
	for line := range lines {
		fmt.Printf("read: %s\n", line)
	}
}

func getLinesChannel(fl io.ReadCloser) <-chan string {
	out := make(chan string, 1)
	str := ""

	go func() {
		defer fl.Close()
		defer close(out)
		for {
			data := make([]byte, 8)
			n, err := fl.Read(data)
			if err != nil {
				break
			}

			data = data[:n]
			if i := bytes.IndexByte(data, '\n'); i != -1 {
				str += string(data)
				data = data[i+1:]
				out <- str
				str = ""
			}
			str += string(data)

			if len(str) != 0 {
				out <- str
			}
		}
	}()

	return out
}
