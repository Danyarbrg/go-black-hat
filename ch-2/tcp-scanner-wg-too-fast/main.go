package main

import (
	"fmt"
	"sync"
	"net"
)

func main() {
	var wg sync.WaitGroup
	for i := 1; i < 65535; i++ {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			address := fmt.Sprintf("127.0.0.1:%d", j)
			conn, err := net.Dial("tcp", address)
			if err != nil {
				return
			}
			conn.Close()
			fmt.Printf("Succeffully connection on port: %d\n", j)
		}(i)
		wg.Wait()
	} 
}