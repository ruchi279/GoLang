package main
import "fmt"

 func add(a, b int) int{
   return a+b
 }

func main(){
  fmt.Println("Starting of the program")
   data := add(5,6)
   fmt.Println("data is :", data)
  defer fmt.Println("Middle of the Program")
  fmt.Println("End of the program")

  // It follow LIFO order if two defer is come at same time
}