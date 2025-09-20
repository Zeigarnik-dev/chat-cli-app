package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
)

// fmt.Println("-----Когда не подключены-----")
// 			fmt.Println("/help - сводка программ")
// 			fmt.Println("/conn - подключение к серверу")
// 			fmt.Println("/ex - закрыть программу")
// 			fmt.Println("-----Когда подключены-----")
// 			fmt.Println("/send имя - отправить сообщение пользователю")
// 			fmt.Println("/list - список активных пользователей")
// 			fmt.Println("/dis - отключится от сервера")

func main() {
	fmt.Println("Здравствуйте это тестовая программа для передачи сообщений")
	fmt.Println("Для справки введите /help")
	reader := bufio.NewReader(os.Stdin)
	for {

	}
}

func ConnectToServer() (net.Conn, error) {
	conn, err := net.Dial("tcp", "127.0.0.1:4545")
	if err != nil {
		return nil, err
	} else {
		return conn, nil
	}
}

func UserList(conn net.Conn, comand string) (users string, er error) {
	if n, err := conn.Write([]byte(comand)); n == 0 || err != nil {
		return "", errors.New("Ошибка отправки команды")
	}
	buff := make([]byte, (1024 * 4))
	n, err := conn.Read(buff)
	if err != nil {
		return "", err
	} else if n < 10 {
		return "", errors.New("Нет онлайн пользователей")
	} else {
		return string(buff[0:n]), nil
	}
}

func SendToUser(conn net.Conn, comand string) (mess string, er error) {
	if n, err := conn.Write([]byte(comand)); n == 0 || err != nil {
		return "", errors.New("Ошибка отправки команды")
	}
	buff := make([]byte, 1024)
	n, err := conn.Read(buff)
	if err != nil {
		return "", err
	} else {
		return string(buff[0:n]), nil
	}
}
