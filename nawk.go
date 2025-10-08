package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

func main() {
    s := flag.String("s", "", "test arg")
    flag.Parse()
    input := flag.Args()

    doMain(*s, input[1])
    fmt.Println(input[0])
}

func doMain(s string, input string) {
    file, err := os.Open(input)
    if err != nil {
        fmt.Println("failed to open file.")
        os.Exit(-1)
    }

    defer file.Close()
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        fmt.Println(scanner.Text())
    }
}