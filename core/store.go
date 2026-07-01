package core

import "time"

var store map[string]*Obj

type Obj struct {
	Value     interface{}
	ExpiresAt int64
}

func init() {
	store = make(map[string]*Obj)
}

func newObj(value interface{}, durationMs int64) *Obj {

	var expiresat int64 = -1 ;
	if durationMs>0{
		expiresat = time.Now().UnixMilli()+durationMs
	}

	return &Obj{
		Value:     value,
		ExpiresAt: expiresat,
	}

}

func PUT(k string , obj * Obj){
	store[k] = obj
}

func GET(k string) *Obj{
	v:= store[k]
	if v!=nil && v.ExpiresAt != -1 && v.ExpiresAt <= time.Now().UnixMilli() {
		delete(store,k)
		return nil
	}
	return v
}

func DEL(k string)bool{
	_,ok := store[k];
	if !ok {
		return false;
	}
	delete(store,k)
	return true;
}