package middleware

import (
	"log"
	"net/http"
	"os"
)

func Chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}

	return handler
}



func LoggingInit() *os.File {
	file, err := os.OpenFile(
		"logs/serverLogs.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0666,
	)
	if err != nil {
		log.Fatal(err)
	}
	
	log.SetOutput(file)

	return file
}