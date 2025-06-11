package utils

import (
	"bytes"
	"encoding/binary"
	"log"
	"os"
)

// simple err handler
func Handle(err error) {
	if err != nil {
		log.Panic(err)
	}
}

// int to hex
func ToHexInt(num int64) []byte {
	buff := new(bytes.Buffer)
	err := binary.Write(buff, binary.BigEndian, num)
	Handle(err)
	return buff.Bytes()
}

// check file
func FileExists(fileAddr string) bool{
	if _,err := os.Stat(fileAddr);os.IsNotExist(err){
		return false
	}
	return true
}
