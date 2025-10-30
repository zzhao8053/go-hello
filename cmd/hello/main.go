package main

import (
	"flag"
	"github.com/zzhao8053/go-hello"
	"os"
)

var name string

func init() {
	flag.StringVar(&name, "name", "World", "name to say hello")
}

func main() {
	flag.Parse()
	s := hello.Hello(name)
	_, err := os.Stdout.WriteString(s)
	if err != nil {
		os.Stderr.WriteString(err.Error())
	}
}
