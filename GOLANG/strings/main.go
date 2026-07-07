package main
import (
  "fmt"
  "strings"
)

func main(){
    data := "apple,orgs,banana,ertt"
    parts := strings.Split(data, ",")
    fmt.Println(parts)

    str := "one two three four two two five"
    count := strings.Count(str, "two")
    fmt.Println("count:", count)

    str = "      Hello ,         Go!   "
    trimmed := strings.TrimSpace(str)
    fmt.Println("trimmed:", trimmed)

    str1 := "Ruchi"
    str2 := "Singh"
    result := strings.Join([]string{str1,str2}, " ")
    fmt.Println("result:", result)
}