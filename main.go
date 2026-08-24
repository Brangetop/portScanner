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

	for port := 0; port <= 65000; port++ {
		wg.Add(1)

		go func(p int) {
			defer wg.Done()
			address := fmt.Sprintf("%s:%d", host, p)
			conn, err := net.DialTimeout("tcp", address, timeout)
			if err != nil {
				// fmt.Println("Port is closed: ", p)
				return
			}

			if err == nil {
				conn.Close()
				fmt.Println(p, "is open")
			}
		}(port)

	}

	wg.Wait()
}
