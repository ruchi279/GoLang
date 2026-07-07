package main
import "fmt"
func main(){
	
//    numbers := []int{1,2,3,4,5}
//    numbers = append(numbers, 3, 10, 12, 14, 6, 23, 57, 88, 44, 28)
//    fmt.Println("Number : ", numbers)
//    fmt.Printf("Number has data type : %T\n", numbers)
//    fmt.Println("Length : ", len(numbers))

//    name := []string{}
//    fmt.Println("name:", name)

       numbers := []int{1,2,3}

       numbers = make([]int, 3, 5)
       numbers = append(numbers,4)
       numbers = append(numbers,199)
       numbers = append(numbers,196)

      fmt.Println("Slice:", numbers)
      fmt.Println("Length:", len(numbers))
      fmt.Println("Capacity:", cap(numbers))
}