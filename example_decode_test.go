package rx_test

import (
	"fmt"
	"log"
	"sort"

	"github.com/cjanietz/rx-go"
)

func ExampleUnmarshal_structTags() {
	type person struct {
		Name  string `rx:"name"`
		Admin bool   `rx:"-"`
	}

	var dst person
	if err := rx.Unmarshal([]byte("alice,5name,4:9"), &dst); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("name=%s admin=%t\n", dst.Name, dst.Admin)
	// Output:
	// name=alice admin=false
}

func ExampleUnmarshal_map() {
	var dst map[string]int
	if err := rx.Unmarshal([]byte("+4b,1+2a,1:a"), &dst); err != nil {
		log.Fatal(err)
	}

	keys := make([]string, 0, len(dst))
	for key := range dst {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Printf("%s=%d\n", key, dst[key])
	}

	// Output:
	// a=1
	// b=2
}
