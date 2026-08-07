package main

import (
	"crudAPI/internal/database"
	"crudAPI/internal/handler"
	"crudAPI/internal/router"
	"fmt"
	"net/http"
	"runtime/debug"
	"crudAPI/internal/migratefunc"
)

func errorhandle(err error){
	if err != nil {
		panic(err)
	}
}
func panichandle(){
	r := recover()
	if r!=nil {
		fmt.Println("error : ",r)
		debug.PrintStack()
	}
}

func main() {

	defer panichandle()

	db , err := database.Pgdbinit()
	errorhandle(err)
	fmt.Println("successfully connected to db")

	defer db.Close()

	err = migratefunc.Runmigrations(db)
	errorhandle(err)
	fmt.Println("migration successfull")

	// var newdb database.Usersdbstr
	// newdb.Dbinit()

	newhandler := handler.NewHandler(db)

	router.Router(newhandler)
	
	fmt.Println("server started at :4000")
	err=http.ListenAndServe(":4000",nil)
	errorhandle(err)
	

	
}