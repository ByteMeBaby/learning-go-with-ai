package main

import "fmt"

func main() {
	// Create a slice of strings
	fruits := []string{"apple", "banana", "cherry"}

	//Apend to it
	fruits  = append(fruits, "Dragon fruit")

	// Loop over it with index and value
    for i, fruit := range fruits {
        fmt.Printf("%d: %s\n", i, fruit)
	}
    
	//Slice it (grab index 1 up to but not including 3)
	subset := fruits[1:3]
	fmt.Println(subset)
}
