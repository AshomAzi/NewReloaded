package main

import (
	"bufio"
	"fmt"
	m "golang/mode"
	"log"
	"os"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}

func main() {
	file := os.Args

	if len(file) == 3 {
		file1, err := os.Open(os.Args[1])
		check(err)
		defer file1.Close()

		file2, err := os.Create(os.Args[2])
		check(err)
		defer file2.Close()

		reader := bufio.NewScanner(file1)
		writer := bufio.NewWriter(file2)

		for reader.Scan() {
			line := reader.Text()
			line = m.HexToBin(line)
			line = m.Quote(line)
			line = m.AtoAn(line)
			line = m.Punc(line)
			writer.WriteString(line + "\n")
		}
		writer.Flush()

	} else {
		fmt.Print("Invalid file names!")
	}
}
