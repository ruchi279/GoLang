package main

import (
"fmt"
"time"
)

func main() {
currentTime := time.Now()

fmt.Println("Current time:", currentTime)
fmt.Printf("Type of currentTime: %T\n", currentTime)

	// yyyy/mm/dd
formatted := currentTime.Format("2006/01/02 3:04 PM")
fmt.Println("Formatted time:", formatted)
}