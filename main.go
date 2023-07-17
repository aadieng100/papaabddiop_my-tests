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
		openConnections[conn] = false
		conn.Write([]byte("bienvenu\n Enter your name:\t"))
		if er != nil {
			log.Fatal(err)
		}
		fmt.Println(openConnections)
		go read(conn, ch, openConnections)
		// go Write(ch)
	}

}
func Write(ch chan User) {
	for message := range ch {
		fmt.Printf("%v:    %v", message.Name, message.message)
	}
}
func read(conn net.Conn, ch chan User, openConnections map[net.Conn]bool) {
	name := make([]byte, 1024)
	L, err := conn.Read(name)
	openConnections[conn] = true
	PreventUsers("", "join", conn, openConnections, string(name[:L-1]))
	History(ch, conn)
	if err != nil {
		return
	}
	for {

		buff := make([]byte, 1024)
		len, err := conn.Read(buff)
		if err != nil {
			PreventUsers("", "exit", conn, openConnections, string(name[:L-1]))
			openConnections[conn] = false
			break

		}
		ch <- User{
			Name:     string(name),
			ConnAdrr: conn,
			message:  string(buff),
		}
		PreventUsers(string(buff[:len]), "new sms", conn, openConnections, string(name[:L-1]))
	}
}
func PreventUsers(s string, task string, conn net.Conn, openConnections map[net.Conn]bool, name string) {
	for item := range openConnections {
		if item != conn && openConnections[item] {
			switch task {
			case "join":
				item.Write([]byte(name + " joined the chat\n"))
			case "exit":
				item.Write([]byte(name + " left the chat\n"))
			default:
				item.Write([]byte(name + ": " + s))
			}

		}
	}
}
func History(ch chan User, conn net.Conn) {
	fmt.Println("history function")
	for c := range ch {
		fmt.Println("looping")
		conn.Write([]byte(c.Name + ":  " + c.message))
	}
	fmt.Println("history function finished")
}
