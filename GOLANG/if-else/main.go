package main
import "fmt"
func main(){
    x := 2 
    if x > 5 {
      fmt.Println("x is greater than 5")
    } else {
        fmt.Println("x is smaller then 5")
     }

      // else if 
       z := 10 
    if z > 10 {
      fmt.Println("z is greater than 10")
    } else if  z > 5 {
        fmt.Println("z is greater than 5 but smaller then 10")
     } else {
          fmt.Println("z is smaller than 5")
     }

     y := 10 
     if x> 5 && y > 5{
        fmt.Println("How are u")
     } else{
          fmt.Println("Learn Programming with hello world")
     }

}