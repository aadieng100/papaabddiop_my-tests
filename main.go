package main

import (
	"fmt"
	"log"
	"net"
	"time"
)

type User struct {
	Name     string
	ConnAdrr net.Conn
	message  string
}

func main() {
	ln, err := net.Listen("tcp", "localhost:9090")
	ch := make(chan User, 1000)
	openConnections := make(map[net.Conn]bool)
	if err != nil {
		log.Fatal(err)
	}
	var History string
	go histoire(ch, &History)
	for {
		conn, er := ln.Accept()
		openConnections[conn] = false
		conn.Write([]byte("bienvenu\n Enter your name:\t"))
		if er != nil {
			log.Fatal(err)
		}
		go read(conn, ch, openConnections, &History)
	}

}

func read(conn net.Conn, ch chan User, openConnections map[net.Conn]bool, h *string) {

	name := make([]byte, 1024)
	L, err := conn.Read(name)
	openConnections[conn] = true
	PreventUsers("", "join", conn, openConnections, string(name[:L-1]))
	if err != nil {
		return
	}

	conn.Write([]byte(*h))
	fmt.Println("the h variable ", *h)
	for {
		conn.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name[:L-1]) + "]: "))
		buff := make([]byte, 1024)
		len, err := conn.Read(buff)
		if err != nil {
			PreventUsers("", "exit", conn, openConnections, string(name[:L-1]))
			openConnections[conn] = false
			break

		}
		ch <- User{
			Name:     "[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name[:L-1]) + "]: ",
			ConnAdrr: conn,
			message:  string(buff[:len-1]),
		}
		PreventUsers(string(buff[:len]), "new sms", conn, openConnections, string(name[:L-1]))
	}
}
func PreventUsers(s string, task string, conn net.Conn, openConnections map[net.Conn]bool, name string) {
	for item := range openConnections {
		if item != conn && openConnections[item] {
			switch task {
			case "join":
				item.Write([]byte(name + " joined the chat!\n"))
			case "exit":
				item.Write([]byte(name + " left the chat!\n"))
			default:
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name) + "]: " + s))
			}

		}
	}
}

func histoire(ch chan User, s *string) {
	*s += "\t\tMessages History\n"
	for c := range ch {
		*s += c.Name + c.message + "\n"
	}
}
// func checkMessage(conn net.Conn) string {
// 	conn.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name[:L-1]) + "]: "))
// 	buff := make([]byte, 1024)
// 	len, err := conn.Read(buff)
// }