package core

import (
	"log"
	"time"
)


func expireSample() float32 {

	var limit int = 20 
	var expiryCount int = 0 

	for key , obj := range store{
		if obj.ExpiresAt != -1 && obj.ExpiresAt <= time.Now().UnixMilli() {
			delete(store,key)
			expiryCount++
		}
		limit--
		if(limit==0){
			break
		}
	}

	if len(store) == 0 {
		return 0.0
	}
	return float32(expiryCount)/float32(len(store))

}

func DeleteExpiredKeys() {

	for {

		frac := expireSample()

		if frac < 0.25 {
			break
		}
	}

	log.Println("deleted the expired keys but total undeleted keys.total keys",len(store))

}