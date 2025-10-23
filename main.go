package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

var path = "C:/Users/LENOVO/Desktop/HM/input.txt"
var notes = "C:/Users/LENOVO/Desktop/HM/notes.txt"

func main() {
	// Task1()
	// Task2()
	Task3()
}
func Task1() {

	file, err := os.OpenFile(
		path,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)

	if err != nil {
		fmt.Println("failed to open file:", err)
		return
	}

	defer file.Close()

	fileOpen, err := os.Open(path)
	if err != nil {
		fmt.Println("failed to read file: ", err)

	}

	scaner := bufio.NewScanner(fileOpen)
	i := 1

	for scaner.Scan() {

		fmt.Printf("\n %v. %v", i, scaner.Text())

		i++

		if i > 10 {
			break
		}

	}

}

func Task2() {

	fileOpen, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("failed to read file: ", err)
		return
	}

	file := strings.Fields(string(fileOpen))

	WordsCounter := make(map[string]int)

	for _, v := range file {
		WordsCounter[v] += 1
	}
	type Top10 struct {
		word  string
		count int
	}

	WordsSlise := []Top10{}
	for k, v := range WordsCounter {
		WordsSlise = append(WordsSlise, Top10{k, v})
	}

	sort.Slice(WordsSlise, func(i, j int) bool {
		return WordsSlise[i].count > WordsSlise[j].count
	})

	i := 0

	fmt.Printf("TOP 10: \n")
	for _, v := range WordsSlise {
		fmt.Printf("Word: [%v] Count: %v\n", v.word, v.count)
		i++
		if i > 10 {
			break
		}
	}
}

func Task3() {
	
	file, err := os.OpenFile(notes, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("failed to open file: ", err)
	}
	defer file.Close()

	now := time.Now()
	f_now := now.Format("02.01.2006 15:04:05")

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите заметку: ")
	note, _ := reader.ReadString('\n')
	note = strings.TrimSpace(note)
	file.WriteString(note)
	file.WriteString(f_now)
	printer, _ := os.ReadFile(notes) 
	fmt.Printf("%v - %v\n", string(printer), f_now)
}
