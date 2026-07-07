package main
import (
     "bufio"
     "fmt"
     "os"
)
func main(){
  fmt.Println("Hey What is ur name?")
//   var name string
//   fmt.Scan(&name)
//   fmt.Println("Hello,Ms.",name)
   
    reader := bufio.NewReader(os.Stdin)
    name, _ := reader.ReadString('\n')
    fmt.Println("Hello, Ms.",name)

}