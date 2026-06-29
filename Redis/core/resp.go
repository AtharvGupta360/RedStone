package core

import (
	"errors"
)


func readLength(data []byte) (int , int ){

	pos , length := 0,0

	for pos = range data {
		b := data[pos]
		if !(b>='0' && b<='9'){
			return length , pos+2
		}
		length = length*10 + int(b-'0')
	}
    

	return 0, 0 
	

}

func readSimpleString(data []byte) (string, int, error) {

	pos := 1 

	for pos < len(data) && data[pos] != '\r' {
		pos++
	}

	if pos == len(data){
		return "",pos,errors.New("invalid simple string")
	}
    
	// 

	return string(data[1:pos]) , pos+2, nil 

}


func readError(data [] byte)(string , int , error){
	return readSimpleString(data)
}


func readInt(data [] byte)(int64 , int , error){

	pos := 1
	val:=int64(0)

	for pos < len(data) && data[pos] != '\r'{

		val = val*10 + int64(data[pos]-'0')
		pos++
	}
     if pos==len(data){
		return 0,pos,errors.New("invalid integer")
	}


	return val,pos+2,nil


}


func readBulkString(data []byte)(string, int , error){

	pos := 1
	
    length , delta := readLength(data[pos:])

	pos+=delta 

	return string(data[pos:pos+length]) , pos+length+2, nil
	

}

func readArray(data []byte) (interface{}, int ,error){
	pos := 1

	length , delta := readLength(data[pos:])
	
	pos+=delta 
     
    var element []interface{} = make([]interface{},length)

	for i := range element{
		val , del , err := DecodeOne(data[pos:])
		if err!=nil {
			return nil,0,err
		}
		element[i] = val
		pos+=del
	}

	return element , pos , nil 

	

}


func DecodeOne(data []byte) (interface{}, int, error) {

	if len(data) == 0 {
		return nil, 0, errors.New("empty data")
	}
	first := data[0]
	switch first {
	case '+':
		return readSimpleString(data)

	case '-':
		return readError(data)

	case ':':
		return readInt(data)

	case '$':
		return readBulkString(data)
	case '*':
		return readArray(data)

	}

	return nil, 0, nil

}

func Decode(data []byte) (interface{}, error) {

	if len(data) == 0 {
		return nil, errors.New("empty data")
	}
	value, _, err := DecodeOne(data)

	return value, err

}