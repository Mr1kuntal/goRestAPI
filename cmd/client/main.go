package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"sync"
	"crudAPI/internal/dto"
	"crudAPI/internal/model"
)

const connstring = "http://localhost:4000/users"

func errorhandle(err error){
	if err!=nil{
		panic(err)
	}
}
func panichandle(){
	rec := recover();
	if rec!=nil{
		fmt.Println("err :",rec)
		debug.PrintStack()
	}
}

func getworker(workerid int,wg *sync.WaitGroup) {
	defer wg.Done()
	resp , err := http.Get(connstring)
	errorhandle(err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	errorhandle(err)
	fmt.Printf("processed by : %d, data: %s\n",workerid,string(body))
}

func postworker(workerid int,wg1 *sync.WaitGroup) {
	defer wg1.Done()
	var tempname = fmt.Sprintf("user_create_by_%d",workerid)
	var newuser = dto.CreateUser{
		Username:tempname,
		Age:25,
		Hobbies:[]string{"maths","exercise"},
	}
	sendingdata , err := json.Marshal(newuser)
	errorhandle(err)
	resp,err := http.Post(connstring,"application/json",bytes.NewReader(sendingdata))
	errorhandle(err)
	defer resp.Body.Close()
	content , err := io.ReadAll(resp.Body)
	errorhandle(err)
	var receiveduser model.User
	err = json.Unmarshal(content,&receiveduser)
	errorhandle(err)
	fmt.Printf("created by : %d, usercreated : %d\n",workerid,receiveduser.ID)
}

func main() {

	var wg sync.WaitGroup
	for i:=1;i<=5;i++{
		wg.Add(1)
		go getworker(i,&wg)
	}

	var wg1 sync.WaitGroup

	for i:=1;i<=10;i++{
		wg1.Add(1)
		go postworker(i,&wg1)
	}

	wg.Wait()
	wg1.Wait()

	fmt.Println("all workers finished")


}
