package main

import (
	"fmt"
	"os"
)

func main () {
	//Wrtie file
	content := []byte("Hello from Go!\nAnd this is line 2")
	err := os.WriteFile("output.txt", content, 0644)

	if err != nil {
		fmt.Println("Error writing", err)
		return
	}

	fmt.Println("File written")

	// Read file
	data, err := os.ReadFile("output.txt")
	if err != nil {
		fmt.Println("Error reading: ", err)
		return
	}

	fmt.Println("File contents: " )
	fmt.Println(string(data))
	

}


