// Spawner: after 25 seconds starts more processes than the container allows.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

func main() {
	for i := 5; i <= 25; i += 5 {
		time.Sleep(5 * time.Second)
		fmt.Printf("spawner: preparing (%ds)\n", i)
	}
	for n := 1; n <= 40; n++ {
		if err := exec.Command("/bin/sleep", "10").Start(); err != nil {
			fmt.Printf("spawner: refused at child %d: %v\n", n, err)
			os.Exit(1)
		}
		fmt.Printf("spawner: child %d started\n", n)
	}
	fmt.Println("spawner: every child started, so no limit was hit")
}
