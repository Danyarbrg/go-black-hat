package main

import (
	"fmt"
	"net"
)

func main() {
	for i := 1; i < 30000; i++ {
		go func(j int) {
			address := fmt.Sprintf("scanme.nmap.org:%d", j)
			conn, err := net.Dial("tcp", address)
			if err != nil {
				return
			}
			conn.Close()
			fmt.Printf("Successfully connected to port: %d\n", j)
		}(i)
	}
}