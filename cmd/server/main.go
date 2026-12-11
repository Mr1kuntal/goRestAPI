package main

import (
	"context"
	"crudAPI/internal/database"
	"crudAPI/internal/handler"
	"crudAPI/internal/middleware"
	"crudAPI/internal/migratefunc"
	"crudAPI/internal/refreshtoken"
	"crudAPI/internal/router"
	"crudAPI/internal/service"
	"crudAPI/internal/token"
	"errors"
	"fmt"
	"github.com/Mr1kuntal/ratelimiter"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"
)

func errorhandle(err error) {
	if err != nil {
		panic(err)
	}
}
func panichandle() {
	r := recover()
	if r != nil {
		fmt.Println("error : ", r)
		// log.Fatal(r)
		debug.PrintStack()
	}
}

func main() {

	defer panichandle()

	logfile := middleware.LoggingInit()
	defer logfile.Close()

	dbinit, err := database.Pgdbinit()
	errorhandle(err)
	fmt.Println("successfully connected to db")
	defer dbinit.Close()

	err = migratefunc.Runmigrations(dbinit)
	errorhandle(err)
	fmt.Println("migration successfull")

	newdb := service.Newpostgresdb(dbinit)

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		panic("JWT_SECRET must be set (in .env) and at least 32 characters")
	}
	tm := token.NewManager([]byte(jwtSecret), "crudAPI", 15*time.Minute)
	rtm := refreshtoken.NewManager(dbinit, 30*24*time.Hour)

	newhandler := handler.NewHandler(newdb, tm, rtm)

	newmux := router.Router(newhandler, tm)
	frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
	if frontendOrigin == "" {
		frontendOrigin = "http://localhost:3000"
	}

	// rl := middleware.NewRatelimiter(5,time.Second*10)
	rdb, err := database.Redisinit()
	errorhandle(err)
	fmt.Println("successfully connected to redis")
	defer rdb.Close()

	limiter, err := ratelimiter.NewRedisLimiter(rdb, ratelimiter.Config{
		Capacity:        5,
		RefillPerSecond: 0.1,
	}, ratelimiter.WithKeyPrefix("crudAPI:ratelimit:"))
	errorhandle(err)

	customHandler := middleware.Chain(
		newmux,
		middleware.Recovery,
		middleware.CORS(frontendOrigin),
		middleware.CSRFProtection(frontendOrigin),
		middleware.RequestID,
		middleware.Logging,
		ratelimiter.Middleware(limiter, ratelimiter.ByIP),
	)

	server := http.Server{
		Addr:              ":8080",
		Handler:           customHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}
	servererrchan := make(chan error, 1)
	go func() {
		fmt.Println("server started at :8080")
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			// panic(err)
			servererrchan <- err
		}
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case <-ctx.Done():
		fmt.Println("server started closing...")
	case err := <-servererrchan:
		panic(err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*20)
	defer cancel()

	err = server.Shutdown(shutdownCtx)
	errorhandle(err)

	err = dbinit.Close()
	errorhandle(err)

	fmt.Println("shutdown complete")

}
