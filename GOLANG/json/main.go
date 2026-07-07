package main

import (
"fmt"
"encoding/json"
)

type Person struct {
Name    string `json:"name"`
Age     int    `json:"age"`
IsAdult bool   `json:"is_adult"`
}

func main() {
fmt.Println("We are learning JSON")

person := Person{
Name:    "John",
Age:     22,
IsAdult: true,
}

fmt.Println("Person Data:", person)

// marshalling , convert into json
jsonData, err := json.MarshalIndent(person, "", "    ")
if err != nil {
fmt.Println("Error:", err)
return
}
fmt.Println(string(jsonData))
}