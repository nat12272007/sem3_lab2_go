package main

import (
	"fmt"
	"strconv"
)

func handleTask6Command(cmd string, args []string) bool {
	if cmd == "LONGEST" {
		if len(args) < 1 {
			return true
		}
		s := args[0]

		m := NewHashMapChaining(1000)
		left := 0
		maxLen := 0
		start := 0

		for right := 0; right < len(s); right++ {
			ch := string(s[right])

			if lastPosStr, ok := m.get(ch); ok {
				if lastPos, err := strconv.Atoi(lastPosStr); err == nil {
					if lastPos >= left {
						left = lastPos + 1
					}
				}
			}

			m.put(ch, strconv.Itoa(right))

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

