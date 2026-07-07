package main
import (
"fmt"
"time"
)

  func sayHello(){
     fmt.Println("Hello, world!")
     time.Sleep(2000*time.Millisecond)
     fmt.Println("sayHello function ended successfully")
  }

  func sayHi(){
    fmt.Println("Hi Ruchi :)")
  }

func main(){
   fmt.Println("Learning goroutines")
   go sayHello()
    go sayHi()

    // wait for a moment to allow the goroutines to finish
    time.Sleep(800* time.Millisecond)
}
