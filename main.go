package main

import (
	"fmt"
	"log"
	"net"
	"time"
)

type User struct {
	Name    string
	message string
}
type Connexion struct {
	Open bool
	Name string
}

func main() {
	ln, err := net.Listen("tcp", "localhost:9090")
	ch := make(chan User, 1000)
	openConnections := make(map[net.Conn]Connexion)
	if err != nil {
		log.Fatal(err)
	}
	var Historic string
	go History(ch, &Historic)
	for {
		conn, er := ln.Accept()
		openConnections[conn] = Connexion{Open: false, Name: ""}
		conn.Write([]byte("bienvenu\n Enter your name:\t"))
		if er != nil {
			log.Fatal(err)
		}
		go read(conn, ch, openConnections, &Historic)
	}

}

func read(conn net.Conn, ch chan User, openConnections map[net.Conn]Connexion, h *string) {

	name := make([]byte, 1024)
	L, err := conn.Read(name)
	openConnections[conn] = Connexion{Open: true, Name: string(name[:L-1])}
	PreventUsers("", "join", conn, openConnections, string(name[:L-1]))
	if err != nil {
		return
	}

	conn.Write([]byte(*h + "\n"))
	fmt.Println("the h variable ", *h)
	for {
		conn.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name[:L-1]) + "]: "))
		buff := make([]byte, 1024)
		len, err := conn.Read(buff)
		if err != nil {
			PreventUsers("", "exit", conn, openConnections, string(name[:L-1]))
			c := openConnections[conn]
			c.Open = false
			break
		}
		ch <- User{
			Name:    "\n[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name[:L-1]) + "]: ",
			message: string(buff[:len-1]),
		}
		PreventUsers(string(buff[:len]), "new sms", conn, openConnections, string(name[:L-1]))
	}
}
func PreventUsers(s string, task string, conn net.Conn, openConnections map[net.Conn]Connexion, name string) {
	fmt.Println("called")
	for item := range openConnections {
		fmt.Println("looping  ", openConnections[item].Open)
		if item != conn && openConnections[item].Open {
			fmt.Println("found")
			switch task {
			case "join":
				item.Write([]byte("\n" + name + " joined the chat!\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			case "exit":
				item.Write([]byte("\n" + name + "left the chat!\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			default:
				item.Write([]byte("\n[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name) + "]: " + s))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			}

		}
	}
}

func History(ch chan User, s *string) {
	*s += "\t\tMessages History\n"
	for c := range ch {
		*s += c.Name + c.message
	}
}
