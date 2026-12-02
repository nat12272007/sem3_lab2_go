package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

type CacheEntry struct {
	key       string
	value     string
	timestamp int
}

var (
	lruCapacity   = 0
	lruSize       = 0
	lruClock      = 0
	lruCacheArray [1000]CacheEntry
	lruMap        = NewHashMapChaining(1000)
)

func saveLruState(out io.Writer) {
	fmt.Fprintf(out, "%d\n", lruCapacity)
	fmt.Fprintf(out, "%d\n", lruSize)
	fmt.Fprintf(out, "%d\n", lruClock)
	for i := 0; i < lruSize; i++ {
		fmt.Fprintf(out, "%s %s %d\n", lruCacheArray[i].key, lruCacheArray[i].value, lruCacheArray[i].timestamp)
	}
}

func loadLruState(scanner *bufio.Scanner) {
	if !scanner.Scan() {
		return
	}
	capVal, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return
	}
	lruCapacity = capVal

	if !scanner.Scan() {
		return
	}
	sizeVal, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return
	}
	lruSize = sizeVal

	if !scanner.Scan() {
		return
	}
	clockVal, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return
	}
	lruClock = clockVal

	lruMap.clear()
	for i := 0; i < lruSize; i++ {
		if !scanner.Scan() {
			break
		}
		lruCacheArray[i].key = scanner.Text()

		if !scanner.Scan() {
			break
		}
		lruCacheArray[i].value = scanner.Text()

		if !scanner.Scan() {
			break
		}
		lruCacheArray[i].timestamp, _ = strconv.Atoi(scanner.Text())

		lruMap.put(lruCacheArray[i].key, lruCacheArray[i].value)
	}
}

func handleTask5Command(cmd string, args []string) bool {
	switch cmd {
	case "LRU_INIT":
		if len(args) >= 1 {
			capVal, err := strconv.Atoi(args[0])
			if err == nil {
				lruCapacity = capVal
			}
		}
		lruSize = 0
		lruClock = 0
		lruMap.clear()
		fmt.Println("OK")
		return true

	case "LRU_SET":
		if len(args) < 2 {
			return true
		}
		k := args[0]
		v := args[1]

		_, exists := lruMap.get(k)

		if exists {
			lruMap.put(k, v)
			for i := 0; i < lruSize; i++ {
				if lruCacheArray[i].key == k {
					lruCacheArray[i].value = v
					lruClock++
					lruCacheArray[i].timestamp = lruClock
					break
				}
			}
		} else {
			if lruSize == lruCapacity {
				if lruCapacity > 0 {
					minIdx := 0
					for i := 1; i < lruSize; i++ {
						if lruCacheArray[i].timestamp < lruCacheArray[minIdx].timestamp {
							minIdx = i
						}
					}
					lruMap.remove(lruCacheArray[minIdx].key)
					lruCacheArray[minIdx].key = k
					lruCacheArray[minIdx].value = v
					lruClock++
					lruCacheArray[minIdx].timestamp = lruClock
					lruMap.put(k, v)
				}
			} else {
				lruCacheArray[lruSize].key = k
				lruCacheArray[lruSize].value = v
				lruClock++
				lruCacheArray[lruSize].timestamp = lruClock
				lruSize++
				lruMap.put(k, v)
			}
		}
		return true

	case "LRU_GET":
		if len(args) < 1 {
			return true
		}
		k := args[0]
		if v, ok := lruMap.get(k); ok {
			fmt.Println(v)
			for i := 0; i < lruSize; i++ {
				if lruCacheArray[i].key == k {
					lruClock++
					lruCacheArray[i].timestamp = lruClock
					break
				}
			}
		} else {
			fmt.Println("NOT_FOUND")
		}
		return true
	}

	return false
}

