package main

import (
	"crudAPI/internal/database"
	"crudAPI/internal/handler"
	"crudAPI/internal/migratefunc"
	"crudAPI/internal/router"
	"crudAPI/internal/service"
	"fmt"
	"net/http"
	"runtime/debug"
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

	dbinit , err := database.Pgdbinit()
	errorhandle(err)
	fmt.Println("successfully connected to db")

	defer dbinit.Close()

	err = migratefunc.Runmigrations(dbinit)
	errorhandle(err)
	fmt.Println("migration successfull")

	newdb := service.Newpostgresdb(dbinit)

	newhandler := handler.NewHandler(newdb)

	router.Router(newhandler)
	
	fmt.Println("server started at :4000")
	err=http.ListenAndServe(":4000",nil)
	errorhandle(err)
	

	
}