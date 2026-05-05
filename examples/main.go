package main

import (
	"fmt"

	php "github.com/gjantsch/php_var_serialization"
)

func main() {
	// Serialize a value to PHP format
	data := map[string]interface{}{
		"name": "John",
		"age":  30,
	}
	serialized := php.Serialize(data)
	fmt.Printf("Serialized: %s\n\n", serialized)

	// Unserialize PHP data
	phpData := `a:2:{s:4:"name";s:4:"John";s:3:"age";i:30;}`
	result, err := php.UnSerialize(phpData)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Unserialized: %v\n", result)
}
