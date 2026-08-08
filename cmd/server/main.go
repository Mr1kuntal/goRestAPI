package main

import (
	"context"
	"crudAPI/internal/database"
	"crudAPI/internal/handler"
	"crudAPI/internal/migratefunc"
	"crudAPI/internal/router"
	"crudAPI/internal/service"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"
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


	server := http.Server{
		Addr: ":4000",
		Handler: nil,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}
	go func(){
		fmt.Println("server started at :4000")
		err := server.ListenAndServe()
		if err!=nil && !errors.Is(err,http.ErrServerClosed){
			panic(err)
		}
	}()

	ctx , stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	<- ctx.Done()
	
	fmt.Println("server started closing...")

	shutdownCtx , cancel := context.WithTimeout(context.Background(),time.Second*20)
	defer cancel()

	err = server.Shutdown(shutdownCtx)
	errorhandle(err)

	err = dbinit.Close()
	errorhandle(err)

	fmt.Println("shutdown complete")

	
}