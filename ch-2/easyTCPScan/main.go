package main

import (
	"fmt"
	"net"
)

func main() {
	for i := 1; i < 1025; i++ {
		address := fmt.Sprintf("scanme.nmap.org:%d", i)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			continue
		}
		fmt.Printf("Conn numbet: %d succeffully: %v\n", i, conn)
		conn.Close()
	}
}