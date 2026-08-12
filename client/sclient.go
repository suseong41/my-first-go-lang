package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
)

const (
	proto  = "tcp"
	server = "127.0.0.1" // local host
	port   = "8080"
)

func main() {
	addr := net.JoinHostPort(server, port)

	conn, err := net.Dial(proto, addr)
	if err != nil {
		fmt.Println("server connect fail", err)
		return
	}
	defer conn.Close()
	fmt.Println("server connect success")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Print("program exit.")
		conn.Close()
		os.Exit(0)
	}()

	go func() {
		buffer := make([]byte, 1024)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				fmt.Println("\nserver close")
				os.Exit(0)
			}
			fmt.Print(string(buffer[:n]))
		}
	}()

	reader := bufio.NewReader(os.Stdin)
	for {
		text, _ := reader.ReadString('\n')
		_, err = conn.Write([]byte(text))
		if err != nil {
			fmt.Println("message transfer fail: ", err)
			break
		}
	}
}
