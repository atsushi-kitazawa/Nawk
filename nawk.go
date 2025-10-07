package main

import (
    "fmt"
    "flag"
)

func main() {
    s := flag.String("s", "", "test arg")
    flag.Parse()
    doMain(*s)
}

func doMain(s string) {
    fmt.Println(s)
}