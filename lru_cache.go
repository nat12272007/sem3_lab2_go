package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

type LRUState struct {
	capacity int
	cache    *DoublyList
}

var lru = &LRUState{
	capacity: 2,
	cache:    NewDoublyList(),
}

func (l *LRUState) findByKey(key int) *LNode {
	prefix := strconv.Itoa(key) + ":"
	for cur := l.cache.GetHead(); cur != nil; cur = cur.Next {
		if strings.HasPrefix(cur.Value, prefix) {
			return cur
		}
	}
	return nil
}

func extractValue(s string) int {
	pos := strings.IndexByte(s, ':')
	if pos == -1 {
		return 0
	}
	v, _ := strconv.Atoi(s[pos+1:])
	return v
}

func handleLRUCommand(cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "LRU_INIT":
		capVal, ok := sc.NextInt()
		if !ok {
			return true
		}
		lru.cache.Clear()
		lru.capacity = capVal
		return true
	case "LRU_SET":
		k, ok1 := sc.NextInt()
		v, ok2 := sc.NextInt()
		if !ok1 || !ok2 {
			return true
		}
		n := lru.findByKey(k)
		if n != nil {
			lru.cache.RemoveNode(n)
		} else if lru.cache.GetCount() >= lru.capacity {
			lru.cache.PopBack()
		}
		lru.cache.PushFront(fmt.Sprintf("%d:%d", k, v))
		return true
	case "LRU_GET":
		k, ok := sc.NextInt()
		if !ok {
			return true
		}
		n := lru.findByKey(k)
		if n == nil {
			fmt.Println("-1")
			return true
		}
		val := extractValue(n.Value)
		lru.cache.RemoveNode(n)
		lru.cache.PushFront(fmt.Sprintf("%d:%d", k, val))
		fmt.Println(val)
		return true
	case "LRU_PRINT":
		fmt.Print("LRU [")
		cur := lru.cache.GetHead()
		first := true
		for cur != nil {
			if !first {
				fmt.Print(", ")
			}
			fmt.Print(cur.Value)
			cur = cur.Next
			first = false
		}
		fmt.Println("]")
		return true
	}
	return false
}

func saveLRUState(out io.Writer) {
	fmt.Fprintf(out, "LRU %d %d\n", lru.cache.GetCount(), lru.capacity)
	for cur := lru.cache.GetHead(); cur != nil; cur = cur.Next {
		fmt.Fprintf(out, "%s ", cur.Value)
	}
	fmt.Fprintln(out)
}

func loadLRUState(sc *ScannerHelper) {
	t, ok1 := sc.Next()
	count, ok2 := sc.NextInt()
	capVal, ok3 := sc.NextInt()
	if !ok1 || !ok2 || !ok3 {
		return
	}
	if t == "LRU" {
		lru.cache.Clear()
		lru.capacity = capVal
		for i := 0; i < count; i++ {
			if kv, ok := sc.Next(); ok {
				lru.cache.PushBack(kv)
			}
		}
	}
}

