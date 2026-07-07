package main
import (
"fmt"
//"io/ioutil"
"net/http"
"encoding/json"
"strings"
)

 type Todo struct{
     UserID int `json:"userId"`
     Id int `json:"id"`
     Title string `json:"title"`
     Completed bool `json:"completed"`
 }

  func performanceRequest(){
     res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
   if err != nil{
        fmt.Println("Error getting : ", err)
          return 
   }

   defer res.Body.Close()

   if res.StatusCode != http.StatusOK{
       fmt.Println("Error in getting Response: ", res.Status)
         return 
   }

   //  Ist method
//      data, err := ioutil.ReadAll(res.Body)
//      if err != nil{
//             fmt.Println("Error Reading:", err)
//              return 
//      }
//       fmt.Println("Data: ", string(data))


// 2nd method 
  var todo Todo
   err = json.NewDecoder(res.Body).Decode(&todo)
  if err != nil{
            fmt.Println("Error decoding:", err)
              return 
     }
       fmt.Println("Todo: ", todo)
}

    func performancePostRequest(){
      todo := Todo{
        UserID: 23,
        Title: "Ruchi Singh",
        Completed: true,
      }
        
        // convert  the todo struct to JSON 
        jsonData, err := json.Marshal(todo)
         if err != nil{
            fmt.Println("Error marshalling :", err)
               return 
         }
           // convert json data  to string 
           jsonString := string(jsonData)

           // convert string data to reader
           jsonReader := strings.NewReader(jsonString)

           myURL := "https://jsonplaceholder.typicode.com/todos"

           // send POST request 
           res,err:= http.Post(myURL, "application/json", jsonReader)
           if err != nil{
             fmt.Println("Error sending request:", err)
                 return 
           }
             defer res.Body.Close()

//              data, _ := ioutil.ReadAll(res.Body)
//              fmt.Println("Response:", string(data))

fmt.Println("Response status:", res.Status)
    }

func main(){
   fmt.Println("we are learning crud")
   // performanceRequest()
   performancePostRequest()
}