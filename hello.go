package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("hello world")
	res, err := http.Get("http://googladsfe.com.br")
	if err != nil {
		log.Fatal(err.Error())

	}
	fmt.Println(res.Header)
}
