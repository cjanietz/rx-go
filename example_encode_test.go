package rx_test

import (
	"bytes"
	"fmt"
	"log"

	"github.com/cjanietz/rx-go"
)

func ExampleMarshal_structTags() {
	type person struct {
		Name  string `rx:"name"`
		Title string `rx:"title,omitempty"`
		Admin bool   `rx:"-"`
	}

	data, err := rx.Marshal(person{Name: "alice", Admin: true})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(data))
	// Output:
	// alice,5name,4:d
}

func ExampleEncoder_stream() {
	type person struct {
		Name string `rx:"name"`
	}

	var buf bytes.Buffer
	enc := rx.NewEncoder(&buf)
	if err := enc.Encode(person{Name: "alice"}); err != nil {
		log.Fatal(err)
	}
	encoded := buf.String()

	var decoded person
	dec := rx.NewDecoder(&buf)
	if err := dec.Decode(&decoded); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("encoded=%q\n", encoded)
	fmt.Printf("decoded=%s\n", decoded.Name)
	// Output:
	// encoded="alice,5name,4:d\n"
	// decoded=alice
}
