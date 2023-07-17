package main

import (
	"fmt"
	"log"
	"net"
)

type User struct {
	Name     string
	ConnAdrr net.Conn
	message  string
}

func main() {
	ln, err := net.Listen("tcp", "localhost:9090")
	ch := make(chan User)
	openConnections := make(map[net.Conn]bool)
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, er := ln.Accept()
		openConnections[conn] = true
		conn.Write([]byte("bienvenu\n Enter your name:\t"))
		if er != nil {
			log.Fatal(err)
		}
		// fmt.Println(conn)
		go read(conn, ch, openConnections)
		go Write(ch)
	}

}
func Write(ch chan User) {
	for message := range ch {
		fmt.Printf("%v:    %v", message.Name, message.message)
	}
}
func read(conn net.Conn, ch chan User, openConnections map[net.Conn]bool) {
	name := make([]byte, 1024)
	Len, _ := conn.Read(name)
	for {

		buff := make([]byte, 1024)
		len, err := conn.Read(buff)
		if err != nil {
			log.Fatal(err)
		}
		ch <- User{
			Name:     string(name[:Len-1]),
			ConnAdrr: conn,
			message:  string(buff[:len]),
		}

		for item := range openConnections {
			if item != conn {
				mes := string(name[:Len-1]) + ":   " + string(buff[:len])
				item.Write([]byte(mes))
			}
		}
	}
}
