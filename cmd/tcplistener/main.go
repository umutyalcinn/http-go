package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

func main() {

	port := ":42069"

	listener, err := net.Listen("tcp", port)
	defer listener.Close()

	if err != nil {
		log.Fatalf("Failed to listen port %s: %v", port, err)
	}

	for {
		conn, err := listener.Accept()
		defer conn.Close()

		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
		}

		log.Printf("Accepted connection!\n")

		lines := getLinesChannel(conn)

		for line := range lines {
			fmt.Printf("read: %s\n", line)
		}
	}
}

func getLinesChannel(f io.ReadCloser) <- chan string {

	out := make(chan string, 1)

	go func() {

		defer f.Close()
		defer close(out)

		str := ""

		for {
			data := make([]byte, 8)
			n, err := f.Read(data)

			if err != nil {
				break;
			}

			data = data[:n]

			if i := bytes.IndexByte(data, '\n'); i != -1 {
				str += string(data[:i])
				data = data[i + 1:]
				out <- str
				str = ""
			}

			str += string(data)
		}

		if len(str) != 0 {
			out <- str
		}

	}()

	return out
}
