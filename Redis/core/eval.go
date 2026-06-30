package core

import (
	"errors"
	"io"
)

func EvalAndRespond(cmd *RedisCmd, conn io.ReadWriter) error {
     switch cmd.Cmd{
	 case "PING" :
		return evalPING(cmd,conn)
	 default:
		return evalPING(cmd,conn)
	 }
	
}

func evalPING(cmd *RedisCmd,conn io.ReadWriter) error {
      
	 var b []byte 
	if len(cmd.Args)>=2{
		return errors.New("ERR wrong number of arguements for PING command")
	}
    
	if len(cmd.Args) == 0 {
        b = Encode("PONG",true)
	} else {
		b = Encode(cmd.Args[0],false)
	}
    
	_,err := conn.Write(b)
	return err
	


}