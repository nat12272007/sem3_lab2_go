package main

import (
	"fmt"
	"hash/fnv"
	"io"
	"strings"
)

const (
	numBuckets = 1000
	tableSize  = 1000
	maxLoop    = 500
)

func hashString(key string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(key))
	return h.Sum64()
}

type HashMapChaining struct {
	buckets [numBuckets]*ForwardList
	size    int
}

func NewHashMapChaining() *HashMapChaining {
	hm := &HashMapChaining{}
	for i := 0; i < numBuckets; i++ {
		hm.buckets[i] = NewForwardList()
	}
	return hm
}

func (hm *HashMapChaining) hash(key string) int {
	return int(hashString(key) % numBuckets)
}

func (hm *HashMapChaining) Put(key, value string) {
	idx := hm.hash(key)
	for cur := hm.buckets[idx].GetHead(); cur != nil; cur = cur.Next {
		pos := strings.IndexByte(cur.Value, ':')
		if pos != -1 && cur.Value[:pos] == key {
			cur.Value = key + ":" + value
			return
		}
	}
	hm.buckets[idx].PushBack(key + ":" + value)
	hm.size++
}

func (hm *HashMapChaining) Get(key string) (string, bool) {
	idx := hm.hash(key)
	for cur := hm.buckets[idx].GetHead(); cur != nil; cur = cur.Next {
		pos := strings.IndexByte(cur.Value, ':')
		if pos != -1 && cur.Value[:pos] == key {
			return cur.Value[pos+1:], true
		}
	}
	return "", false
}

func (hm *HashMapChaining) Remove(key string) bool {
	idx := hm.hash(key)
	cur := hm.buckets[idx].GetHead()
	var prev *FNode
	for cur != nil {
		pos := strings.IndexByte(cur.Value, ':')
		if pos != -1 && cur.Value[:pos] == key {
			if prev != nil {
				hm.buckets[idx].RemoveAfter(prev)
			} else {
				hm.buckets[idx].PopFront()
			}
			hm.size--
			return true
		}
		prev = cur
		cur = cur.Next
	}
	return false
}

func (hm *HashMapChaining) Clear() {
	for i := 0; i < numBuckets; i++ {
		hm.buckets[i].Clear()
	}
	hm.size = 0
}

func (hm *HashMapChaining) Save(out io.Writer) {
	fmt.Fprintf(out, "%d\n", hm.size)
	for i := 0; i < numBuckets; i++ {
		for cur := hm.buckets[i].GetHead(); cur != nil; cur = cur.Next {
			fmt.Fprintf(out, "%s ", cur.Value)
		}
	}
	fmt.Fprintln(out)
}

func (hm *HashMapChaining) Load(sc *ScannerHelper) {
	hm.Clear()
	n, ok := sc.NextInt()
	if !ok {
		return
	}
	for i := 0; i < n; i++ {
		kv, ok := sc.Next()
		if !ok {
			break
		}
		if pos := strings.IndexByte(kv, ':'); pos != -1 {
			hm.Put(kv[:pos], kv[pos+1:])
		}
	}
}

type cuckooEntry struct {
	key   string
	value string
	used  bool
}

type HashMapCuckoo struct {
	table1 [tableSize]cuckooEntry
	table2 [tableSize]cuckooEntry
	size   int
}

func NewHashMapCuckoo() *HashMapCuckoo {
	return &HashMapCuckoo{}
}

func (hm *HashMapCuckoo) hash1(key string) int {
	return int(hashString(key) % tableSize)
}

func (hm *HashMapCuckoo) hash2(key string) int {
	return int((hashString(key)/tableSize + 1) % tableSize)
}

func (hm *HashMapCuckoo) Put(key, value string) {
	if _, ok := hm.Get(key); ok {
		i1 := hm.hash1(key)
		if hm.table1[i1].used && hm.table1[i1].key == key {
			hm.table1[i1].value = value
			return
		}
		i2 := hm.hash2(key)
		if hm.table2[i2].used && hm.table2[i2].key == key {
			hm.table2[i2].value = value
			return
		}
	}
	curKey, curVal := key, value
	for loop := 0; loop < maxLoop; loop++ {
		i1 := hm.hash1(curKey)
		if !hm.table1[i1].used {
			hm.table1[i1] = cuckooEntry{key: curKey, value: curVal, used: true}
			hm.size++
			return
		}
		curKey, hm.table1[i1].key = hm.table1[i1].key, curKey
		curVal, hm.table1[i1].value = hm.table1[i1].value, curVal

		i2 := hm.hash2(curKey)
		if !hm.table2[i2].used {
			hm.table2[i2] = cuckooEntry{key: curKey, value: curVal, used: true}
			hm.size++
			return
		}
		curKey, hm.table2[i2].key = hm.table2[i2].key, curKey
		curVal, hm.table2[i2].value = hm.table2[i2].value, curVal
	}
	hm.Clear()
	hm.Put(key, value)
}

func (hm *HashMapCuckoo) Get(key string) (string, bool) {
	i1 := hm.hash1(key)
	if hm.table1[i1].used && hm.table1[i1].key == key {
		return hm.table1[i1].value, true
	}
	i2 := hm.hash2(key)
	if hm.table2[i2].used && hm.table2[i2].key == key {
		return hm.table2[i2].value, true
	}
	return "", false
}

func (hm *HashMapCuckoo) Remove(key string) bool {
	i1 := hm.hash1(key)
	if hm.table1[i1].used && hm.table1[i1].key == key {
		hm.table1[i1].used = false
		hm.size--
		return true
	}
	i2 := hm.hash2(key)
	if hm.table2[i2].used && hm.table2[i2].key == key {
		hm.table2[i2].used = false
		hm.size--
		return true
	}
	return false
}

func (hm *HashMapCuckoo) Clear() {
	for i := 0; i < tableSize; i++ {
		hm.table1[i].used = false
		hm.table2[i].used = false
	}
	hm.size = 0
}

func (hm *HashMapCuckoo) Save(out io.Writer) {
	fmt.Fprintf(out, "%d\n", hm.size)
	for i := 0; i < tableSize; i++ {
		if hm.table1[i].used {
			fmt.Fprintf(out, "%s:%s ", hm.table1[i].key, hm.table1[i].value)
		}
	}
	for i := 0; i < tableSize; i++ {
		if hm.table2[i].used {
			fmt.Fprintf(out, "%s:%s ", hm.table2[i].key, hm.table2[i].value)
		}
	}
	fmt.Fprintln(out)
}

func (hm *HashMapCuckoo) Load(sc *ScannerHelper) {
	hm.Clear()
	n, ok := sc.NextInt()
	if !ok {
		return
	}
	for i := 0; i < n; i++ {
		kv, ok := sc.Next()
		if !ok {
			break
		}
		if pos := strings.IndexByte(kv, ':'); pos != -1 {
			hm.Put(kv[:pos], kv[pos+1:])
		}
	}
}

var (
	h1 = NewHashMapChaining()
	h2 = NewHashMapCuckoo()
)

func handleHashCommand(cmd string, sc *ScannerHelper) bool {
	switch cmd {
	case "H1_SET":
		k, ok1 := sc.Next()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			h1.Put(k, v)
		}
		return true
	case "H1_GET":
		if k, ok := sc.Next(); ok {
			if v, found := h1.Get(k); found {
				fmt.Println(v)
			} else {
				fmt.Println("NOT_FOUND")
			}
		}
		return true
	case "H1_DEL":
		if k, ok := sc.Next(); ok {
			if h1.Remove(k) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	case "H1_CLEAR":
		h1.Clear()
		return true
	case "H2_SET":
		k, ok1 := sc.Next()
		v, ok2 := sc.Next()
		if ok1 && ok2 {
			h2.Put(k, v)
		}
		return true
	case "H2_GET":
		if k, ok := sc.Next(); ok {
			if v, found := h2.Get(k); found {
				fmt.Println(v)
			} else {
				fmt.Println("NOT_FOUND")
			}
		}
		return true
	case "H2_DEL":
		if k, ok := sc.Next(); ok {
			if h2.Remove(k) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	case "H2_CLEAR":
		h2.Clear()
		return true
	}
	return false
}

func saveHashState(out io.Writer) {
	fmt.Fprint(out, "H1 ")
	h1.Save(out)
	fmt.Fprint(out, "H2 ")
	h2.Save(out)
}

func loadHashState(sc *ScannerHelper) {
	if t, ok := sc.Next(); ok && t == "H1" {
		h1.Load(sc)
	}
	if t, ok := sc.Next(); ok && t == "H2" {
		h2.Load(sc)
	}
}

