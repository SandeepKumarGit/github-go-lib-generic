package main

import (
	"fmt"
	"strconv"
	"sync"
)

func main() {
	i := 100000
	nGoRoutines := 5
	wg := &sync.WaitGroup{}
	mp := map[string]int{}
	sk := sync.RWMutex{}

	for j := 0; j < nGoRoutines; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				sk.Lock() // lock both i and map
				if i <= 0 {
					sk.Unlock()
					break
				}
				key := strconv.Itoa(i)
				mp[key] = 1
				i--
				sk.Unlock()
			}
		}()
	}

	wg.Wait()

	sk.RLock()
	fmt.Println("Number of entries in map:", len(mp))
	sk.RUnlock()
}
