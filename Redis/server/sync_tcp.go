//go:build linux		
package server
import (
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"

	"github.com/AtharvGupta360/RedStone/config"
	"github.com/AtharvGupta360/RedStone/core"
)

func readCommand(conn io.ReadWriter) (*core.RedisCmd, error){
	var buf [1024]byte 
	n , err := conn.Read(buf[:])
	if err != nil{
		return nil, err
	}

	// Parse RESP into Go interfaces
	val , err := core.DecodeArrayStrings(buf[:n])
	if err != nil {
		return nil, err
	}

	return &core.RedisCmd{
		Cmd:  strings.ToUpper(val[0]),
		Args: val[1:],
	}, nil
}

func RespondError(conn io.ReadWriter,err error) {
	_,err = conn.Write([]byte( fmt.Sprintf("-%s\r\n",err)))

}

func RespondOk(conn io.ReadWriter) error{
	_,err := conn.Write([]byte("+OK\r\n"))
	return err
}

func respond(cmd *core.RedisCmd, conn io.ReadWriter){
	// Send an error for "COMMAND" to prevent redis-cli crash

	err := core.EvalAndRespond(cmd,conn)
	if err != nil {
	      RespondError(conn,err)
	}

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

		log.Printf("Parsed Command: %s, Args: %v\n", cmd.Cmd, cmd.Args)
		respond(cmd, conn)

		
	}
}


	
}