package main

import (
	"fmt"
	"net/http"
)


var task1 = "Office"
var task2 = "GYM"
var task3 = "Upskilling"
var taskItems = []string{task1, task2, task3}

func main(){
	http.HandleFunc("/", helloUser)
	http.HandleFunc("/show-tasks", showTasks)
	http.ListenAndServe(":8080", nil)
}

func helloUser(writer http.ResponseWriter, request *http.Request){
	var greeting = "Welcome User"
	fmt.Fprintln(writer, greeting);
}
func showTasks(writer http.ResponseWriter, request *http.Request){
	for _, task := range taskItems{
		fmt.Fprintln(writer, task)
	}
}