package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

var (
	arr   = NewArray(4)
	mySet = NewSet()
)

func saveToFile(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		return
	}
	defer file.Close()

	fmt.Fprintln(file, "ARRAY")
	fmt.Fprintln(file, arr.length())
	for i := 0; i < arr.length(); i++ {
		fmt.Fprintf(file, "%s ", arr.get(i))
	}
	fmt.Fprintln(file)

	fmt.Fprintln(file, "SET")
	se := mySet.getAll()
	fmt.Fprintln(file, mySet.size())
	for cur := se.getHead(); cur != nil; cur = cur.next {
		fmt.Fprintln(file, cur.value)
	}

	saveHashState(file)
	saveLruState(file)
}

func loadFromFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	if !scanner.Scan() {
		return
	}
	if scanner.Text() == "ARRAY" {
		if scanner.Scan() {
			n, err := strconv.Atoi(scanner.Text())
			if err == nil {
				arr.clear()
				for i := 0; i < n; i++ {
					if scanner.Scan() {
						arr.pushBack(scanner.Text())
					}
				}
			}
		}
	}

	if !scanner.Scan() {
		return
	}
	if scanner.Text() == "SET" {
		if scanner.Scan() {
			n, err := strconv.Atoi(scanner.Text())
			if err == nil {
				mySet.clear()
				for i := 0; i < n; i++ {
					if scanner.Scan() {
						mySet.add(scanner.Text())
					}
				}
			}
		}
	}

	loadHashState(scanner)
	loadLruState(scanner)
}

func processCommand(cmdLine string) {
	fields := strings.Fields(cmdLine)
	if len(fields) == 0 {
		return
	}
	cmd := fields[0]
	args := fields[1:]

	if cmd == "SAVE" {
		if len(args) >= 1 {
			saveToFile(args[0])
		}
		return
	}
	if cmd == "LOAD" {
		if len(args) >= 1 {
			loadFromFile(args[0])
		}
		return
	}

	if handleSetCommand(mySet, cmd, args) {
		return
	}
	if handleTask3Command(mySet, cmd, args) {
		return
	}
	if handleTask4Command(arr, cmd, args) {
		return
	}
	if handleTask5Command(cmd, args) {
		return
	}
	if handleTask6Command(cmd, args) {
		return
	}
	if handleHashCommand(cmd, args) {
		return
	}

	if cmd == "PRINT" {
		fmt.Print("Array: [ ")
		for i := 0; i < arr.length(); i++ {
			fmt.Printf("%s ", arr.get(i))
		}
		fmt.Println("]")

		e := mySet.getAll()
		fmt.Print("Set: { ")
		for cur := e.getHead(); cur != nil; cur = cur.next {
			fmt.Printf("%s ", cur.value)
		}
		fmt.Println("}")
		return
	}

	fmt.Printf("Unknown command: %s\n", cmd)
}

func main() {
	filename := ""
	query := ""

	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--query" && i+1 < len(os.Args) {
			i++
			query = os.Args[i]
		} else if os.Args[i] == "--file" && i+1 < len(os.Args) {
			i++
			filename = os.Args[i]
		}
	}

	if filename != "" {
		loadFromFile(filename)
	}

	if query != "" {
		processCommand(query)
		if filename != "" {
			saveToFile(filename)
		}
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "EXIT" || line == "QUIT" {
				break
			}
			if line == "" {
				continue
			}
			processCommand(line)
		}
		if err := scanner.Err(); err != nil && err != io.EOF {
			fmt.Fprintln(os.Stderr, "Ошибка чтения ввода:", err)
		}
	}

	fmt.Println("[Программа завершена.]")
}

