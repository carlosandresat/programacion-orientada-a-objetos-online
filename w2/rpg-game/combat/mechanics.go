package combat

import "fmt"

// Capitalized fields and functions are EXPORTED (Public)
type Enemy struct {
	Name string
	HP   int
}

func PerformAction() {
	fmt.Println("Combat package initialized.")
}

// Executed automatically ONCE when the package is loaded
func init() {
	fmt.Println("[System] Combat database loaded successfully.")
}
