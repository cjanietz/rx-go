package rx_test

import (
	"fmt"
	"log"

	"github.com/cjanietz/rx-go"
)

func ExampleValueAt_raw() {
	data := []byte("projects,8title,5:h/dashboard/projects,j:Eroutes,6:O")

	raw, err := rx.ValueAt(data, "/routes/~1dashboard~1projects/title")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(raw))
	// Output:
	// projects,8
}

func ExampleValueAt_unmarshal() {
	type route struct {
		Title string `rx:"title"`
	}

	data := []byte("projects,8title,5:h/dashboard/projects,j:Eroutes,6:O")

	raw, err := rx.ValueAt(data, "/routes/~1dashboard~1projects")
	if err != nil {
		log.Fatal(err)
	}

	var dst route
	if err := rx.Unmarshal(raw, &dst); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("title=%s\n", dst.Title)
	// Output:
	// title=projects
}
