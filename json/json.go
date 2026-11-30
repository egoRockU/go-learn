package main

import (
	"fmt"
	"encoding/json"
	"time"
)

func main() {

	type Message struct {
		Name string
		Body string
		Time time.Time
	}

	m := Message{"Alice", "Hello", time.Date(2011, 1, 25, 0, 0, 0, 0, time.UTC)}

	b, err := json.Marshal(m)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(b))

}