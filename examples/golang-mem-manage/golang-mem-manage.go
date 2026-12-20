package main

import (
	"fmt"
	"runtime"
)

var globalCache []byte 

func main() {
	for i := 0; i < 1_000_000; i++ {
		data := make([]byte, 1024)

		
		globalCache = append(globalCache, data...)

		
		ch := make(chan struct{})
		go func(d []byte) {
			_ = d
			<-ch
		}(data)

		if i%100_000 == 0 {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			fmt.Printf("Iteração %d — Alocado: %d MB\n", i, m.Alloc/1024/1024)
		}
	}
}   