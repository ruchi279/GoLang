package main

import (
     "fmt"
     "net/url"
)

func main(){
    fmt.Println("learning URL") 
    myURL := "https://www.example.com/search?q=golang+url"
    fmt.Printf("Type of URL: %T\n", myURL)

    parsedURL, err := url.Parse(myURL)
    if err != nil{
        fmt.Println("Can't parse URL", err)
          return
    }
     fmt.Printf("Type of URL: %T\n", parsedURL)

     fmt.Println("Scheme:", parsedURL.Scheme)
     fmt.Println("Host:", parsedURL.Host)
     fmt.Println("Path:", parsedURL.Path)
     fmt.Println("RawQuery:", parsedURL.RawQuery)

     // modifying URL components
     parsedURL.Path = "/newPath"
     parsedURL.RawQuery = "username=iamruchi"

     // create url
     newUrl := parsedURL.String()
      fmt.Println("new URL:", newUrl)
}