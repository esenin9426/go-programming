// UDP: сервер отвечает на каждую датаграмму её же текстом в верхнем регистре.
//
//	go run ./examples/network/udpecho
//	echo -n "привет" | nc -u -w1 localhost 9001
package main

import (
	"bytes"
	"log"
	"net"
)

func main() {
	conn, err := net.ListenPacket("udp", ":9001")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	log.Println("UDP слушает", conn.LocalAddr())

	buf := make([]byte, 64*1024) // максимальный размер UDP-датаграммы
	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			log.Println("read:", err)
			continue
		}
		// Одна датаграмма = одно сообщение целиком: в отличие от TCP, склейки нет.
		reply := bytes.ToUpper(buf[:n])
		if _, err := conn.WriteTo(reply, addr); err != nil {
			log.Println("write:", err)
		}
	}
}
