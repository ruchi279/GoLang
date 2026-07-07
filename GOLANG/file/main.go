package main
import (
"fmt"
"io"
"os"
)

func main(){
//    file,err := os.Create("example.txt")
//    if err != nil{
//        fmt.Println("Error while creating file: ", err)
//           return
//    }
//      defer file.Close()

//      content := "hello world by Ruchi"
//      _, errors := io.WriteString(file, content+"\n")
//      if errors != nil{
//         fmt.Println("Error while writing file:" , errors)
//            return   
//      }

//      fmt.Println("successfully create file")

      file, err := os.Open("example.txt")
      if err != nil{
       fmt.Println("Error while creating file: ", err)
          return
      }
       defer file.Close()
       buffer := make([]byte, 1024)

       //Read the file content into buffer
       for {
           n, err := file.Read(buffer)
           if err == io.EOF{
	break
           }
             if err != nil{
                fmt.Println("Error while reading file", err)
                  return 
             }

             //Process the read content
             fmt.Println(string(buffer[:n]))
       }
 }