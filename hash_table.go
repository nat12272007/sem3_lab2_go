package main

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"io"
	"math/rand"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

type HashMapChaining struct {
	capacity int
	size     int
	buckets  []*ForwardList
}

func NewHashMapChaining(cap int) *HashMapChaining {
	if cap <= 0 {
		cap = 1000
	}
	buckets := make([]*ForwardList, cap)
	for i := 0; i < cap; i++ {
		buckets[i] = NewForwardList()
	}
	return &HashMapChaining{
		capacity: cap,
		size:     0,
		buckets:  buckets,
	}
}

func hashString(key string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(key))
	return h.Sum64()
}

func (hm *HashMapChaining) hashFunc(key string) int {
	return int(hashString(key) % uint64(hm.capacity))
}

func (hm *HashMapChaining) put(key, value string) {
	idx := hm.hashFunc(key)
	cur := hm.buckets[idx].getHead()
	for cur != nil {
		pos := strings.IndexByte(cur.value, ':')
		var k string
		if pos != -1 {
			k = cur.value[:pos]
		} else {
			k = cur.value
		}
		if k == key {
			cur.value = key + ":" + value
			return
		}
		cur = cur.next
	}
	hm.buckets[idx].pushBack(key + ":" + value)
	hm.size++
}

func (hm *HashMapChaining) get(key string) (string, bool) {
	idx := hm.hashFunc(key)
	for cur := hm.buckets[idx].getHead(); cur != nil; cur = cur.next {
		pos := strings.IndexByte(cur.value, ':')
		if pos != -1 {
			k := cur.value[:pos]
			if k == key {
				return cur.value[pos+1:], true
			}
		}
	}
	return "", false
}

func (hm *HashMapChaining) remove(key string) bool {
	idx := hm.hashFunc(key)
	cur := hm.buckets[idx].getHead()
	var prev *FNode = nil
	for cur != nil {
		pos := strings.IndexByte(cur.value, ':')
		var k string
		if pos != -1 {
			k = cur.value[:pos]
		} else {
			k = cur.value
		}
		if k == key {
			if prev != nil {
				hm.buckets[idx].removeAfter(prev)
			} else {
				hm.buckets[idx].popFront()
			}
			hm.size--
			return true
		}
		prev = cur
		cur = cur.next
	}
	return false
}

func (hm *HashMapChaining) contains(key string) bool {
	_, ok := hm.get(key)
	return ok
}

func (hm *HashMapChaining) getSize() int {
	return hm.size
}

func (hm *HashMapChaining) clear() {
	for i := 0; i < hm.capacity; i++ {
		hm.buckets[i].clear()
	}
	hm.size = 0
}

func (hm *HashMapChaining) save(out io.Writer) {
	fmt.Fprintf(out, "%d\n", hm.size)
	for i := 0; i < hm.capacity; i++ {
		for cur := hm.buckets[i].getHead(); cur != nil; cur = cur.next {
			fmt.Fprintf(out, "%s ", cur.value)
		}
	}
	fmt.Fprint(out, "\n")
}

func (hm *HashMapChaining) load(scanner *bufio.Scanner) {
	hm.clear()
	if !scanner.Scan() {
		return
	}
	n, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return
	}
	for i := 0; i < n; i++ {
		if scanner.Scan() {
			kv := scanner.Text()
			pos := strings.IndexByte(kv, ':')
			if pos != -1 {
				k := kv[:pos]
				v := kv[pos+1:]
				hm.put(k, v)
			}
		}
	}
}

func (hm *HashMapChaining) getAllKeys(out *ForwardList) {
	for i := 0; i < hm.capacity; i++ {
		for cur := hm.buckets[i].getHead(); cur != nil; cur = cur.next {
			pos := strings.IndexByte(cur.value, ':')
			if pos != -1 {
				out.pushBack(cur.value[:pos])
			} else {
				out.pushBack(cur.value)
			}
		}
	}
}

type CuckooEntry struct {
	key   string
	value string
	used  bool
}

type HashMapCuckoo struct {
	capacity int
	size     int
	table1   []CuckooEntry
	table2   []CuckooEntry
}

func NewHashMapCuckoo(cap int) *HashMapCuckoo {
	if cap <= 0 {
		cap = 1000
	}
	return &HashMapCuckoo{
		capacity: cap,
		size:     0,
		table1:   make([]CuckooEntry, cap),
		table2:   make([]CuckooEntry, cap),
	}
}

func (hm *HashMapCuckoo) hash1(key string) int {
	return int(hashString(key) % uint64(hm.capacity))
}

func (hm *HashMapCuckoo) hash2(key string) int {
	return int((hashString(key)/uint64(hm.capacity) + 1) % uint64(hm.capacity))
}

func (hm *HashMapCuckoo) put(key, value string) {
	if _, ok := hm.get(key); ok {
		idx := hm.hash1(key)
		if hm.table1[idx].used && hm.table1[idx].key == key {
			hm.table1[idx].value = value
			return
		}
		idx = hm.hash2(key)
		if hm.table2[idx].used && hm.table2[idx].key == key {
			hm.table2[idx].value = value
			return
		}
	}

	curKey := key
	curVal := value
	for loop := 0; loop < 500; loop++ {
		idx1 := hm.hash1(curKey)
		if !hm.table1[idx1].used {
			hm.table1[idx1].key = curKey
			hm.table1[idx1].value = curVal
			hm.table1[idx1].used = true
			hm.size++
			return
		}
		curKey, hm.table1[idx1].key = hm.table1[idx1].key, curKey
		curVal, hm.table1[idx1].value = hm.table1[idx1].value, curVal

		idx2 := hm.hash2(curKey)
		if !hm.table2[idx2].used {
			hm.table2[idx2].key = curKey
			hm.table2[idx2].value = curVal
			hm.table2[idx2].used = true
			hm.size++
			return
		}
		curKey, hm.table2[idx2].key = hm.table2[idx2].key, curKey
		curVal, hm.table2[idx2].value = hm.table2[idx2].value, curVal
	}

	hm.clear()
	hm.put(key, value)
}

func (hm *HashMapCuckoo) get(key string) (string, bool) {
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

func (hm *HashMapCuckoo) remove(key string) bool {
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

func (hm *HashMapCuckoo) contains(key string) bool {
	_, ok := hm.get(key)
	return ok
}

func (hm *HashMapCuckoo) getSize() int {
	return hm.size
}

func (hm *HashMapCuckoo) clear() {
	for i := 0; i < hm.capacity; i++ {
		hm.table1[i].used = false
		hm.table2[i].used = false
	}
	hm.size = 0
}

func (hm *HashMapCuckoo) save(out io.Writer) {
	fmt.Fprintf(out, "%d\n", hm.size)
	for i := 0; i < hm.capacity; i++ {
		if hm.table1[i].used {
			fmt.Fprintf(out, "%s:%s ", hm.table1[i].key, hm.table1[i].value)
		}
	}
	for i := 0; i < hm.capacity; i++ {
		if hm.table2[i].used {
			fmt.Fprintf(out, "%s:%s ", hm.table2[i].key, hm.table2[i].value)
		}
	}
	fmt.Fprint(out, "\n")
}

func (hm *HashMapCuckoo) load(scanner *bufio.Scanner) {
	hm.clear()
	if !scanner.Scan() {
		return
	}
	n, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return
	}
	for i := 0; i < n; i++ {
		if scanner.Scan() {
			kv := scanner.Text()
			pos := strings.IndexByte(kv, ':')
			if pos != -1 {
				k := kv[:pos]
				v := kv[pos+1:]
				hm.put(k, v)
			}
		}
	}
}

var (
	h1 = NewHashMapChaining(1000)
	h2 = NewHashMapCuckoo(1000)
)

func handleHashCommand(cmd string, args []string) bool {
	switch cmd {
	case "H1_SET":
		if len(args) >= 2 {
			h1.put(args[0], args[1])
		}
		return true
	case "H1_GET":
		if len(args) >= 1 {
			if v, ok := h1.get(args[0]); ok {
				fmt.Println(v)
			} else {
				fmt.Println("NOT_FOUND")
			}
		}
		return true
	case "H1_DEL":
		if len(args) >= 1 {
			if h1.remove(args[0]) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	case "H1_CLEAR":
		h1.clear()
		return true
	case "H2_SET":
		if len(args) >= 2 {
			h2.put(args[0], args[1])
		}
		return true
	case "H2_GET":
		if len(args) >= 1 {
			if v, ok := h2.get(args[0]); ok {
				fmt.Println(v)
			} else {
				fmt.Println("NOT_FOUND")
			}
		}
		return true
	case "H2_DEL":
		if len(args) >= 1 {
			if h2.remove(args[0]) {
				fmt.Println("TRUE")
			} else {
				fmt.Println("FALSE")
			}
		}
		return true
	case "H2_CLEAR":
		h2.clear()
		return true
	case "HASH_ANALYZE":
		if len(args) < 2 {
			return true
		}
		capVal, err1 := strconv.Atoi(args[0])
		n, err2 := strconv.Atoi(args[1])
		if err1 != nil || err2 != nil {
			return true
		}
		if n > capVal*2 {
			n = capVal * 2
		}

		keys := make([]string, n)
		var totalStrMem uintptr = 0
		for i := 0; i < n; i++ {
			var sb strings.Builder
			for j := 0; j < 8; j++ {
				sb.WriteByte(byte('a' + rand.Intn(26)))
			}
			key := sb.String()
			keys[i] = key
			totalStrMem += uintptr(len(key) + 1 + 3 + 1)
		}

		chain := NewHashMapChaining(capVal)
		chainCollisions := 0
		for i := 0; i < n; i++ {
			idx := chain.hashFunc(keys[i])
			if chain.buckets[idx].getHead() != nil {
				chainCollisions++
			}
			chain.put(keys[i], "val")
		}

		searches := 10000
		start := time.Now()
		for i := 0; i < searches; i++ {
			chain.get(keys[rand.Intn(n)])
		}
		chainTime := float64(time.Since(start).Nanoseconds()) / float64(searches)

		chainMem := uintptr(capVal)*unsafe.Sizeof(ForwardList{}) + uintptr(n)*unsafe.Sizeof(FNode{}) + totalStrMem

		cuckoo := NewHashMapCuckoo(capVal)
		cuckooCollisions := 0
		for i := 0; i < n; i++ {
			idx1 := cuckoo.hash1(keys[i])
			idx2 := cuckoo.hash2(keys[i])
			if (cuckoo.table1[idx1].used && cuckoo.table1[idx1].key != keys[i]) ||
				(cuckoo.table2[idx2].used && cuckoo.table2[idx2].key != keys[i]) {
				cuckooCollisions++
			}
			cuckoo.put(keys[i], "val")
		}

		start = time.Now()
		for i := 0; i < searches; i++ {
			cuckoo.get(keys[rand.Intn(n)])
		}
		cuckooTime := float64(time.Since(start).Nanoseconds()) / float64(searches)

		cuckooMem := uintptr(2*capVal)*unsafe.Sizeof(CuckooEntry{}) + totalStrMem

		fmt.Println("Анализ хэширования:")
		fmt.Printf("Размер таблицы: %d, элементов: %d\n", capVal, n)
		fmt.Println("Метод цепочек:")
		fmt.Printf("  Коллизий: %d\n", chainCollisions)
		fmt.Printf("  Среднее время поиска: %v нс\n", chainTime)
		fmt.Printf("  Расход памяти: %d байт\n", chainMem)
		fmt.Println("Метод кукушки:")
		fmt.Printf("  Коллизий: %d\n", cuckooCollisions)
		fmt.Printf("  Среднее время поиска: %v нс\n", cuckooTime)
		fmt.Printf("  Расход памяти: %d байт\n", cuckooMem)

		return true
	}

	return false
}

func saveHashState(out io.Writer) {
	fmt.Fprint(out, "H1 ")
	h1.save(out)
	fmt.Fprint(out, "H2 ")
	h2.save(out)
}

func loadHashState(scanner *bufio.Scanner) {
	if !scanner.Scan() {
		return
	}
	if scanner.Text() == "H1" {
		h1.load(scanner)
	}
	if !scanner.Scan() {
		return
	}
	if scanner.Text() == "H2" {
		h2.load(scanner)
	}
}

