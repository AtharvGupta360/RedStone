package core

import (
	"fmt"
	"testing"
)


func TestSimpleStringDecode(t *testing.T){
   cases := map[string]string{
	"+Hello\r\n": "Hello",
	"+OK\r\n": "OK",
   }

   for k,v := range cases{
       
	  value , _ := Decode([]byte(k))

	  if v!=value{
		t.Fail()
	  }

	
   }
   

}

func TestError(t *testing.T){
   cases := map[string]string{
	"-ERRORMESSAGE\r\n": "ERRORMESSAGE",
	"-Commandnotfound\r\n": "Commandnotfound",
   }

   for k,v := range cases{
       
	  value , _ := Decode([]byte(k))

	  if v!=value{
		t.Fail()
	  }

	
   }
   

}

func TestInt(t *testing.T){
	cases := map[string]int64{
		":100\r\n": 100,
		":1\r\n": 1,
		":-50\r\n": -50,
	}

	for k,v := range cases{
		value , _ := Decode([]byte(k))
		if v!=value{
			t.Fail()
		}

	}
	

}


func TestBulkString(t *testing.T){
	cases := map[string]string{
		"$5\r\nhello\r\n": "hello",
		"$5\r\nRedis\r\n": "Redis",
		"$10\r\nHello Redis\r\n": "Hello Redis",
	}

	for k,v := range cases{
		value , _ := Decode([]byte(k))
		if v!=value{
			t.Fail()
		}

	}
	

}

func TestArray(t *testing.T) {
	cases := map[string][]interface{}{
		"*0\r\n": {},
		"*2\r\n$5\r\nhello\r\n$5\r\nworld\r\n": {"hello", "world"},
		"*3\r\n:1\r\n:2\r\n:3\r\n": {int64(1), int64(2), int64(3)},
		"*5\r\n:1\r\n:2\r\n:3\r\n:4\r\n$5\r\nhello\r\n": {
			int64(1), int64(2), int64(3), int64(4), "hello",
		},
		"*2\r\n*3\r\n:1\r\n:2\r\n:3\r\n*2\r\n+hello\r\n-world\r\n": {
			[]interface{}{int64(1), int64(2), int64(3)},
			[]interface{}{"hello", "world"},
		},
	}

	for k, v := range cases {
		value, _ := Decode([]byte(k))
		array := value.([]interface{})

		if len(array) != len(v) {
			t.Fail()
		}

		for i := range array {
			if fmt.Sprintf("%v", v[i]) != fmt.Sprintf("%v", array[i]) {
				t.Fail()
			}
		}
	}
}