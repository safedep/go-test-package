// Command go-test-package prints the name of this test package.
package main

import (
	"fmt"

	testpkg "github.com/safedep/go-test-package"
)

func main() {
	fmt.Println(testpkg.Name)
}
