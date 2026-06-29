package server

import (
	
	"io"
	"log"
	"net"
	"strconv"


	"github.com/AtharvGupta360/RedStone/config"
)

func readCommand(conn net.Conn) (string , error){
	 
	var buf [1024]byte 
	n , err := conn.Read(buf[:])

	if err != nil{
		return "",err
	}

	command := string(buf[:n])

	return command,nil


	
}

func respond(cmd string , conn net.Conn) error{


	    _, err := conn.Write([]byte(cmd))
		if err!=nil{
			return err 
		}


	return nil
}
func RunSyncTcpServer() {

log.Println("Starting a tcp server on ", config.Host, config.Port)

var con_clients int = 0 ;

lsnr ,err := net.Listen("tcp", config.Host+":"+strconv.Itoa(config.Port))
if err!=nil{
	panic(err)
}

defer lsnr.Close()
for {
	conn,err := lsnr.Accept()
	if err!=nil{
		panic(err)
	}
	con_clients++
	 
	log.Println("Client connected with address", conn.RemoteAddr(),"Concurrent Clients : ",con_clients)

	for{

		cmd , err := readCommand(conn)

		if err!=nil{
			conn.Close()
			con_clients--
			log.Println("Client disconnected with address", conn.RemoteAddr(),"Concurrent Clients : ",con_clients)

			if err == io.EOF{
				break 
			}
			log.Println("readCommand Error : ",err)

		}

		log.Println("Command ",cmd)
		if err = respond(cmd,conn) ; err!=nil{
			log.Println("error writing" , err)
		}

		
	}
}


	
}