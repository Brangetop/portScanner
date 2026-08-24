package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)

func main() {
	host := "google.com"
	timeout := 2 * time.Second

	var wg sync.WaitGroup

	for port := 0; port <= 1024; port++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			address := fmt.Sprintf("%s:%d", host, p)
			conn, err := net.DialTimeout("tcp", address, timeout)
			if err != nil {
				fmt.Println("Port is closed: ", port)
			}

			if err == nil {
				conn.Close()
				fmt.Println(conn)
			}
		}(port)

	}

	wg.Wait()
}
