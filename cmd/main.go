package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logServer := log.New(os.Stdout, `serv `, log.LstdFlags|log.Lshortfile)
	serv := server.CreateServer(logServer)
	logServer.Println(serv.Server.Addr)
	if err := serv.Server.ListenAndServe(); err != nil {
		logServer.Fatal(err)
	}

}
