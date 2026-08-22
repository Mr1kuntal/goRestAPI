package main

import (
	"context"
	"crudAPI/internal/database"
	"crudAPI/internal/handler"
	"crudAPI/internal/middleware"
	"crudAPI/internal/migratefunc"
	"crudAPI/internal/router"
	"crudAPI/internal/service"
	"crudAPI/internal/session"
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
		// log.Fatal(r)
		debug.PrintStack()
	}
}

func main() {
	
	defer panichandle()

	logfile := middleware.LoggingInit()
	defer logfile.Close()

	dbinit , err := database.Pgdbinit()
	errorhandle(err)
	fmt.Println("successfully connected to db")
	defer dbinit.Close()

	err = migratefunc.Runmigrations(dbinit)
	errorhandle(err)
	fmt.Println("migration successfull")

	newdb := service.Newpostgresdb(dbinit)

	sm := session.NewManager(dbinit, 24*time.Hour)

	newhandler := handler.NewHandler(newdb, sm)

	newmux := router.Router(newhandler, sm)

	rl := middleware.NewRatelimiter(5,time.Second*10)

	customHandler := middleware.Chain(
		newmux,
		middleware.Recovery,
		middleware.CORS,
		middleware.RequestID,
		middleware.Logging,
		middleware.RateLimit(rl),
	)


	server := http.Server{
		Addr: ":4000",
		Handler: customHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}
	servererrchan := make(chan error,1)
	go func(){
		fmt.Println("server started at :4000")
		err := server.ListenAndServe()
		if err!=nil && !errors.Is(err,http.ErrServerClosed){
			// panic(err)
			servererrchan <- err
		}
	}()

	ctx , stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case <-ctx.Done():
		fmt.Println("server started closing...")
	case err:= <- servererrchan :
		panic(err)
	}

	shutdownCtx , cancel := context.WithTimeout(context.Background(),time.Second*20)
	defer cancel()

	err = server.Shutdown(shutdownCtx)
	errorhandle(err)

	err = dbinit.Close()
	errorhandle(err)

	fmt.Println("shutdown complete")

	
}