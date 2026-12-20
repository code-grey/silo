// Number cruncher: keeps four goroutines busy for 45 seconds, then exits cleanly.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	end := time.Now().Add(45 * time.Second)
	var wg sync.WaitGroup
	for worker := 1; worker <= 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			last := time.Now()
			for n := uint64(1); time.Now().Before(end); n++ {
				if n%1024 == 0 && time.Since(last) > 5*time.Second {
					fmt.Printf("cruncher: worker %d still going (%d steps)\n", worker, n)
					last = time.Now()
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("cruncher: done")
}
