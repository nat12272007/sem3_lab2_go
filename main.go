package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ScannerHelper struct {
	tokens []string
	pos    int
}

func NewScannerHelper(input string) *ScannerHelper {
	return &ScannerHelper{
		tokens: strings.Fields(input),
		pos:    0,
	}
}

func (s *ScannerHelper) Next() (string, bool) {
	if s.pos >= len(s.tokens) {
		return "", false
	}
	tok := s.tokens[s.pos]
	s.pos++
	return tok, true
}

func (s *ScannerHelper) NextInt() (int, bool) {
	tok, ok := s.Next()
	if !ok {
		return 0, false
	}
	v, err := strconv.Atoi(tok)
	if err != nil {
		return 0, false
	}
	return v, true
}

func (s *ScannerHelper) Rewind(steps int) {
	if s.pos >= steps {
		s.pos -= steps
	} else {
		s.pos = 0
	}
}

var (
	arr   = NewArray(4)
	flist = NewForwardList()
	dlist = NewDoublyList()
	stk   = NewStack(4)
	q     = NewQueue(4)
	mySet = NewSet()
)

func saveToFile(path string) {
	out, err := os.Create(path)
	if err != nil {
		return
	}
	defer out.Close()

	fmt.Fprintf(out, "Массив %d\n", arr.GetSize())
	for i := 0; i < arr.GetSize(); i++ {
		fmt.Fprintf(out, "%s ", arr.GetElement(i))
	}

	fmt.Fprintf(out, "\nОднСписок %d\n", flist.GetCount())
	for cur := flist.GetHead(); cur != nil; cur = cur.Next {
		fmt.Fprintf(out, "%s ", cur.Value)
	}

	fmt.Fprintf(out, "\nДвСписок %d\n", dlist.GetCount())
	for cur := dlist.GetHead(); cur != nil; cur = cur.Next {
		fmt.Fprintf(out, "%s ", cur.Value)
	}

	fmt.Fprintf(out, "\nСтек %d\n", stk.GetTop()+1)
	for i := 0; i <= stk.GetTop(); i++ {
		fmt.Fprintf(out, "%s ", stk.GetElement(i))
	}

	fmt.Fprintf(out, "\nОчередь %d\n", q.GetCount())
	for i := 0; i < q.GetCount(); i++ {
		fmt.Fprintf(out, "%s ", q.GetElement(i))
	}

	fmt.Fprintf(out, "\nМножество %d\n", mySet.Size())
	for _, s := range mySet.GetAll() {
		fmt.Fprintf(out, "%s ", s)
	}
	fmt.Fprintln(out)

	saveDependencyState(out)
	saveHashState(out)
	saveLRUState(out)
}

func loadFromFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("[Файл не найден, создадим новый: %s]\n", path)
		return
	}
	sc := NewScannerHelper(string(data))
	for {
		typ, ok1 := sc.Next()
		n, ok2 := sc.NextInt()
		if !ok1 || !ok2 {
			break
		}
		if n < 0 || n > 1000000 {
			n = 0
		}

		switch typ {
		case "Массив":
			for i := 0; i < n; i++ {
				if v, ok := sc.Next(); ok {
					arr.PushBack(v)
				}
			}
		case "ОднСписок":
			for i := 0; i < n; i++ {
				if v, ok := sc.Next(); ok {
					flist.PushBack(v)
				}
			}
		case "ДвСписок":
			for i := 0; i < n; i++ {
				if v, ok := sc.Next(); ok {
					dlist.PushBack(v)
				}
			}
		case "Стек":
			for i := 0; i < n; i++ {
				if v, ok := sc.Next(); ok {
					stk.Push(v)
				}
			}
		case "Очередь":
			for i := 0; i < n; i++ {
				if v, ok := sc.Next(); ok {
					q.Push(v)
				}
			}
		case "Множество":
			for i := 0; i < n; i++ {
				if v, ok := sc.Next(); ok {
					mySet.Add(v)
				}
			}
		case "Задача1":
			sc.Rewind(2)
			loadDependencyState(sc)
		case "H1":
			sc.Rewind(2)
			loadHashState(sc)
		case "LRU":
			sc.Rewind(2)
			loadLRUState(sc)
		default:
			for i := 0; i < n; i++ {
				if _, ok := sc.Next(); !ok {
					break
				}
			}
		}
	}
}

func processCommand(query string) {
	sc := NewScannerHelper(query)
	cmd, ok := sc.Next()
	if !ok {
		return
	}

	if cmd == "PRINT" {
		target, _ := sc.Next()
		switch target {
		case "myarr":
			arr.Print()
		case "mylist":
			flist.Print()
		case "mydlist":
			dlist.Print()
		case "mystack":
			stk.Print()
		case "myqueue":
			q.Print()
		case "myset":
			e := mySet.GetAll()
			fmt.Print("{ ")
			for _, s := range e {
				fmt.Print(s + " ")
			}
			fmt.Println("}")
		}
		return
	}

	if handleArrayCommand(arr, cmd, sc) {
		return
	}
	if handleForwardListCommand(flist, cmd, sc) {
		return
	}
	if handleDoublyListCommand(dlist, cmd, sc) {
		return
	}
	if handleStackCommand(stk, cmd, sc) {
		return
	}
	if handleQueueCommand(q, cmd, sc) {
		return
	}
	if handleSetCommand(mySet, cmd, sc) {
		return
	}

	if handleTask1Command(cmd, sc) {
		return
	}
	if handleTask3Command(mySet, cmd, sc) {
		return
	}
	if handleTask4Command(arr, cmd, sc) {
		return
	}
	if handleHashCommand(cmd, sc) {
		return
	}
	if handleTask6Command(cmd, sc) {
		return
	}
	if handleLRUCommand(cmd, sc) {
		return
	}

	fmt.Printf("[Ошибка: неизвестная команда: %s]\n", cmd)
}

func main() {
	var filePath string
	var queries []string

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--file" && i+1 < len(args) {
			i++
			filePath = args[i]
		} else if args[i] == "--query" && i+1 < len(args) {
			i++
			queries = append(queries, args[i])
		}
	}

	if filePath == "" {
		filePath = "data.txt"
		fmt.Println("[файл не указан, запись сюда: data.txt]")
	}

	loadFromFile(filePath)

	for _, qr := range queries {
		processCommand(qr)
	}

	saveToFile(filePath)
	fmt.Println("\n[Программа завершена.]")
}

