package main 

import (
	"fmt"
	"net/http"
)



func main(){
  

	fmt.Println("server started ")


	http.ListenAndServe(":8080", nil)
}