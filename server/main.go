package main

import (
	"fmt"
	"net"
	"strings"
)

var users = make(map[string]net.Conn)

func main() {
	listener, err := net.Listen("tcp", ":4545")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()

	fmt.Println("Server is listening...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			conn.Close()
			continue
		}
		go HandlConnect(conn)
	}
}

func HandlConnect(conn net.Conn) {
	defer conn.Close()

	for {
		inp := make([]byte, (1024 * 4))
		n, err := conn.Read(inp)
		if n == 0 || err != nil {
			fmt.Println(err)
			break
		}
		command := string(inp[:n])
		parts := strings.Fields(command)
		switch parts[0] {
		case "/nick":
			_, ok := users[parts[1]]
			if ok {
				conn.Write([]byte("Этот ник занят"))
			} else {
				users[parts[1]] = conn
			}
		case "/list":
			if len(users) != 0 {
				tempusers := strings.Join(getUsers(users), ",")
				conn.Write([]byte(tempusers))
				tempusers = ""
			} else {
				conn.Write([]byte("0"))
			}
		}

		fmt.Println(conn.LocalAddr())
		fmt.Println(conn.RemoteAddr())

	}
}

func getUsers(users map[string]net.Conn) []string {
	temp := []string{}
	for name := range users {
		temp = append(temp, name)
	}
	return temp
}
