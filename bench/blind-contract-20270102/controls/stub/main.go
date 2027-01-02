// Command stub stands in for a product program: it prints STUB_OUT and exits with STUB_EXIT. A case that passes
// against it proves nothing about the product.
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if s := os.Getenv("STUB_OUT"); s != "" {
		fmt.Println(s)
	}
	code, _ := strconv.Atoi(os.Getenv("STUB_EXIT"))
	os.Exit(code)
}
