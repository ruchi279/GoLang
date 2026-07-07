package main
import (
    "fmt"
     "strconv"
)
func main(){
    var num int = 42
    fmt.Println("Type of num is", num)
    fmt.Printf("Type of num is %T\n", num)

    var data float64= float64(num)
    fmt.Println("data is", data)
    fmt.Printf("Type of data is %T\n", data)

    num = 123
    str := strconv.Itoa(num)
    fmt.Println("str is", str)
    fmt.Printf("Type of str is %T\n", str)


}