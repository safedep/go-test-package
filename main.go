// Command go-test-package prints the name of this test package.
package main

import (
	"fmt"

	"github.com/safedep/go-test-package/testpkg"
)

func main() {
	fmt.Println(testpkg.Name)
}
