package main

import (
	"log"
	"net"
	"netcat/errors"
	"time"
)

func main() {
	ln, err := net.Listen("tcp", "localhost:9090")
	ch := make(chan errors.User, 1000)
	openConnections := make(map[net.Conn]errors.Connexion)
	if err != nil {
		log.Fatal(err)
	}
	var Historic string
	go History(ch, &Historic)
	for {
		conn, er := ln.Accept()
		if er != nil {
			log.Fatal(err)
		}
		if errors.IsChatFull(openConnections) {
			conn.Write([]byte("the chat is full CIAO\n"))
			conn.Close()
			continue
		}
		// read name and messages from
		//the new user
		go read(conn, ch, openConnections, &Historic)
	}

}

func read(conn net.Conn, ch chan errors.User, openConnections map[net.Conn]errors.Connexion, historic *string) {
	// register the new user with open:false
	// so that he can't get messages before inter his name
	openConnections[conn] = errors.Connexion{Open: false, Name: ""}


	conn.Write([]byte("bienvenu\n Enter your name:\t"))
	name, err := errors.CheckNAme(conn)
	if err != nil {
		return
	}
	//Now that we have the user's name
	// turn open to true in order to let him receive new massages
	openConnections[conn] = errors.Connexion{Open: true, Name: string(name)}

	//Inform all clients the a new user join the chat
	PreventUsers("", "join", conn, openConnections, string(name))

	//Write the historic of messages of the new client
	conn.Write([]byte(*historic + "\n"))

	for {
		message, err := errors.CheckMessage(name, conn)
		if err != nil {
			//the user left the chat
			PreventUsers("", "exit", conn, openConnections, string(name))
			c := openConnections[conn]
			c.Open = false
			break
		}
		// register the new message in the channel
		// so that the historic variable can receive it
		ch <- errors.User{
			Name:    "\n[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name) + "]: ",
			Message: string(message),
		}
		//Send the new message to all connected clients
		PreventUsers(string(message), "new sms", conn, openConnections, string(name))
	}
}

// This fonction inform all conneted clients if
// an action occurs (join, leave, or new message)
func PreventUsers(s string, task string, conn net.Conn, openConnections map[net.Conn]errors.Connexion, name string) {

	for item := range openConnections {
		if item != conn && openConnections[item].Open {
			switch task {
			case "join":
				item.Write([]byte("\n" + name + " joined the chat!\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			case "exit":
				item.Write([]byte("\n" + name + " left the chat!\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			default: //new message
				item.Write([]byte("\n[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name) + "]: " + s + "\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			}

		}
	}
}

// This function return the historic of discution
// every new message write in the channel is add to the variable
// Historic
func History(ch chan errors.User, Historic *string) {
	for c := range ch {
		*Historic += c.Name + c.Message
	}
}
