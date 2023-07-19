package errors

import (
	"net"
	"strings"
	"time"
)

type User struct {
	Name    string
	Message string
}
type Connexion struct {
	Open bool
	Name string
}

func CheckNAme(conn net.Conn) (string, error) {
	for {
		name := make([]byte, 1024)
		L, err := conn.Read(name)
		if err != nil {
			return "", err
		}
		word := string(name[:L-1])
		if len(word) > 0 && !strings.Contains(word, " ") && len(word) <= 20 && IsAlphaNumeric(word) {
			return word, err
		} else {
			conn.Write([]byte("Invalid Name\nMaximum 20 caracters. Only alphanumeric caraters are allow !!!\nEnter your name:\t"))
		}
	}
}
func CheckMessage(name string, conn net.Conn) (string, error) {
	for {
		conn.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name) + "]: "))
		buff := make([]byte, 1024)
		l, err := conn.Read(buff)
		if err != nil {
			return "", err
		}
		message := string(buff[:l-1])
		if len(message) > 0 && !IsWhiteSpace(message) {
			return message, err
		} else {
			conn.Write([]byte("Invalid message \nEmpty messages and white spaces are not allow!!\n"))
		}
	}
}
func IsAlphaNumeric(s string) bool {
	for _, c := range s {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}
func IsWhiteSpace(s string) bool {
	for _, c := range s {
		if c != ' ' {
			return false
		}
	}
	return true
}
func IsChatFull(Connexions map[net.Conn]Connexion) bool {
	count := 0
	for conn := range Connexions {
		if Connexions[conn].Open {
			count++
		}
	}
	return count >= 10
}
