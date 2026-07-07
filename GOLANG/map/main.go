package main
import "fmt"
func main(){
   studentGrades := make(map[string]int)

   studentGrades["prince"] =35
   studentGrades["ruchi"] =100
   studentGrades["eettr"] =45
   studentGrades["wertd"] =89
   studentGrades["srishti"] =68

   fmt.Println("Marks of ruchi :", studentGrades["ruchi"])

   studentGrades["eettr"] = 89
   fmt.Println("new Marks of eettr :", studentGrades["eettr"])

     delete(studentGrades, "eettr")
     fmt.Println("Marks of eettr :", studentGrades["eettr"])

     // checking if a key exists 
     grades, exists := studentGrades["David"]
     fmt.Println("Grades of David :", grades)
     fmt.Println("David exists :", exists)

      // Range 
      for index, value := range studentGrades{
          fmt.Printf("Key is %s and marks is %d\n", index, value)
      }}