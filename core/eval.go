//go:build linux

package core

import (
	"errors"
	"io"
	"log"
	"strconv"
	"time"
)

var RESP_NIL []byte = []byte("$-1\r\n")

func EvalAndRespond(cmd *RedisCmd, conn io.ReadWriter) error {
	switch cmd.Cmd {
	case "PING":
		return evalPING(cmd, conn)
	case "SET":
		return evalSET(cmd.Args, conn)
	case "GET":
		return evalGET(cmd.Args, conn)
	case "TTL":
		return evalTTL(cmd.Args, conn)
	case "DEL":
		return evalDEL(cmd.Args,conn)
	case "EXPIRE":
		return evalEXPIRE(cmd.Args,conn)
	

	default:
		return errors.New("ERR unknown command")
	}

}

func evalPING(cmd *RedisCmd, conn io.ReadWriter) error {

	var b []byte
	if len(cmd.Args) >= 2 {
		return errors.New("ERR wrong number of arguements for PING command")
	}

	if len(cmd.Args) == 0 {
		b = Encode("PONG", true)
	} else {
		b = Encode(cmd.Args[0], false)
	}

	_, err := conn.Write(b)
	return err

}

func evalSET(args []string, conn io.ReadWriter) error {

	if len(args) < 2 {
		return errors.New("ERR wrong number of arguements for SET command")
	}

	key := args[0]
	value := args[1]

	var exDurationMs int64 = -1

	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "EX", "ex":
			if i+1 >= len(args) {
				return errors.New("ERR wrong number of arguements for SET command")
			}
			exDurationSec, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil {
				return errors.New("(error) ERR value not an integer or out of range")
			}
			exDurationMs = exDurationSec * 1000
			i++

		default:
			return errors.New("(error) ERR syntax error")

		}
	}

	PUT(key, newObj(value, exDurationMs))
	conn.Write([]byte("+OK\r\n"))
	return nil

}

func evalGET(args []string, conn io.ReadWriter) error {

	if len(args) != 1 {
		return errors.New("ERR wrong number of arguements for GET command")
	}

	key := args[0]

	obj := GET(key)

	if obj == nil {
		conn.Write(RESP_NIL)
		return nil
	}

	if obj.ExpiresAt != -1 && obj.ExpiresAt <= time.Now().UnixMilli() {
		//DEL(key)
		conn.Write(RESP_NIL)
		return nil
	}

	conn.Write(Encode(obj.Value, false))

	return nil

}

func evalTTL(args []string, conn io.ReadWriter) error {

	if len(args) != 1 {
		return errors.New("ERR wrong number of arguements for TTL command")
	}

	key := args[0]

	obj := GET(key)

	if obj == nil {
		//log.Println("ihihih")
		conn.Write(RESP_NIL)
		return nil
	}

	// -1 return if no exp set
	if obj.ExpiresAt == -1 {
		conn.Write([]byte(":-1\r\n"))
		return nil
	}

	durationMs := obj.ExpiresAt - time.Now().UnixMilli()

	// key already exp
	if durationMs < 0 {
		conn.Write([]byte(":-2\r\n"))
		return nil
	}

	conn.Write(Encode(int64(durationMs/1000), false))

	return nil

}

func evalDEL(args []string, conn io.ReadWriter) error {


  count:= 0
   for i := 0 ; i<len(args);i++{
		if DEL(args[i]){
			count++
		}

   }

	conn.Write(Encode(int64(count),false))
	return nil

}


func evalEXPIRE(args []string, conn io.ReadWriter) error {

	if len(args)<=1{
		return  errors.New("(err) error invalid argurments in expire eval function")
	}
   
	var key string = args[0]
	exDurationSec , err := strconv.ParseInt(args[1],10,64)
	if err!=nil{
		return errors.New("(error) ERR value not an integer or out of range")
	}

	 obj := GET(key)
	if obj == nil {
		conn.Write(Encode(int64(0),false))
		return nil
	}
	obj.ExpiresAt = time.Now().UnixMilli()+exDurationSec*1000

	conn.Write(Encode(int64(1),false))
	return nil
   
	



}
