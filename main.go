package main

import(
	"flag"
	"log"
	"github.com/AtharvGupta360/RedStone/config"
	"github.com/AtharvGupta360/RedStone/server"
	//"fmt"
)

func setupFlags(){
  flag.StringVar(&config.Host,"host","0.0.0.0","Host to bind to")
  flag.IntVar(&config.Port,"port",7379,"Port to bind to")
  flag.Parse()
}

func main() {
	setupFlags()
	log.Println("Starting the Server")
	server.RunAsyncTcpServer()
	
}