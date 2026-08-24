package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	host := "google.com"
	timeout := 2 * time.Second

	go func() {

	}()
	for port := 0; port <= 1024; port++ {
		address := fmt.Sprintf("%s:%d", host, port)
		conn, err := net.DialTimeout("tcp", address, timeout)
		if err != nil {
			fmt.Println("Port is closed: ", port)
			continue
		}

		conn.Close()
		fmt.Println(conn)
	}

}
