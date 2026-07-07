package main
import "fmt"

 func modifyValueByReference(num *int){
      *num = *num+20
 }

func main(){
//    var num int
   num := 2
//    var ptr *int
//    ptr = &num

   ptr := &num

//    fmt.Println("Num has value:", num)
     fmt.Println("pointer contains:", ptr)
      fmt.Println("Data contains through Pointer:", *ptr)

      value := 10
      modifyValueByReference(&value)
      fmt.Println("Modified value:", value)

}