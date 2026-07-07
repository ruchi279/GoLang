package main
import "fmt"
type Person struct{
   FirstName string
   LastName string
   Age      int
}

 func main(){
   var prince Person
   fmt.Println("Prince Person:", prince)

         // Method1
   prince.FirstName = "Prince"
   prince.LastName = "Aggarwal"
   prince.Age = 24
   fmt.Println("Prince Person:", prince)

      // Method2
    person1 := Person{
      FirstName: "Ruchi",
      LastName: "Singh",
      Age: 20,
    }
     fmt.Println("Person 1:", person1)
 }