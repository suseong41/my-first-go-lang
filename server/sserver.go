package main

/*
 go 에서는 while없이 for만
 for i := 0; i < 10; ++i{
 }

 defer는 함수가 종료되기 직전 무조건 실행할 코드 예약
 [] byte는 동적 바이트 배열
 익명 함수: go func() {}()
*/

import (
	"fmt"
	"io"
	"net"
	"strings"
)

const (
	proto = "tcp"
	host  = "0.0.0.0" // any
	port  = "8080"
)

func hConnection(conn net.Conn) {
	defer conn.Close()
	clientAddr := conn.RemoteAddr().String()

	fmt.Printf("client connect: %s\n", clientAddr)

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			if err == io.EOF {
				fmt.Printf("[%s] client exit.\n", clientAddr)
				break
			} else if strings.Contains(err.Error(), "forcibly close") || strings.Contains(err.Error(), "connection reset") {
				fmt.Printf("[%s] client connect fail.\n", clientAddr)
				break
			} else {
				fmt.Printf("[%s] data recieve error: %v\n", clientAddr, err)
			}
		}

		received := string(buffer[:n])
		fmt.Printf("[%s] %s", clientAddr, received)

		response := "server echo: " + received
		conn.Write([]byte(response))
	}
}

func main() {
	addr := net.JoinHostPort(host, port)

	listener, err := net.Listen(proto, addr)
	if err != nil {
		fmt.Println("listen fail", err)
		return
	}
	defer listener.Close()

	fmt.Printf("running %s server %s\n", proto, addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("connect fail", err)
			continue
		}

		go hConnection(conn)
	}
}
