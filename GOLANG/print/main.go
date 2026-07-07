//   Println vs Printf

package main
import "fmt"
func main(){
     age:= 25
     name:= "Alice"
     height:= 5.34543
     fmt.Println("age:", age, "height:", height, "name:", name)


     fmt.Printf("age is %d\n" , age)
     fmt.Printf("height is %2f\n" , height)
     fmt.Printf("Type of name is %T\n" , name)
 
     fmt.Printf("Age is %d\n", age)
     fmt.Printf("Name: %s, Age: %d , Height: %.2f\n", name, age, height)

}