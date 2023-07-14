package main

import (
	"fmt"
	"log"
	"net"
)

type User struct {
	Name    net.Conn
	message string
}

func main() {
	ln, err := net.Listen("tcp", "localhost:9090")
	ch := make(chan User, 10)
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, er := ln.Accept()
		conn.Write([]byte("bienvenu"))
		if er != nil {
			log.Fatal(err)
		}
		fmt.Println(conn)
		go read(conn, ch)
		go Write(ch)
	}

}
func Write(ch chan User) {
	for message := range ch {
		fmt.Println(message)
	}
}
func read(conn net.Conn, ch chan User) {
	for {

		buff := make([]byte, 1024)
		len, err := conn.Read(buff)
		if err != nil {
			log.Fatal(err)
		}
		// var b string
		// fmt.Printf("%s", buff[:len])
		ch <- User{
			Name:    conn,
			message: string(buff[:len]),
		}
	}
}
