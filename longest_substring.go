package main

import (
	"fmt"
	"strconv"
)

func handleTask6Command(cmd string, sc *ScannerHelper) bool {
	if cmd == "LONGEST" {
		s, ok := sc.Next()
		if !ok {
			return true
		}
		hm := NewHashMapChaining()
		left, maxLen, start := 0, 0, 0
		for right := 0; right < len(s); right++ {
			ch := string(s[right])
			if lastPosStr, found := hm.Get(ch); found {
				lastPos, _ := strconv.Atoi(lastPosStr)
				if lastPos >= left {
					left = lastPos + 1
				}
			}
			hm.Put(ch, strconv.Itoa(right))
			if right-left+1 > maxLen {
				maxLen = right - left + 1
				start = left
			}
		}
		fmt.Printf("Длина: %d\n", maxLen)
		if maxLen > 0 {
			fmt.Printf("Подстрока: %s\n", s[start:start+maxLen])
		}
		return true
	}
	return false
}

