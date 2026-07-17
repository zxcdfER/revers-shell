package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

func otpr(readerclient, readcomand *bufio.Reader, writecomand *bufio.Writer, wg *sync.WaitGroup) {
	fmt.Print("Введите команду которую хотите запустить на устройстве:")
	cmd, err := readcomand.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	}
	cmd = strings.TrimSpace(cmd)
	_, err = writecomand.WriteString(cmd + "\n")
	if err != nil {
		fmt.Println(err)
	}
	writecomand.Flush()
	go func() {
		for {
			out, err := readerclient.ReadString('\n')
			if err != nil {
				break
			}
			fmt.Print(out)
		}
	}()
	wg.Done()
}
func main() {
	var wg sync.WaitGroup
	serv, err := net.Listen("tcp", "127.0.0.1:20800")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Сервер заработал")
	client, err := serv.Accept()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Подключился клиент")
	reados := bufio.NewReader(client)
	oss, err := reados.ReadString('\n')
	fmt.Println(oss)
	readcomand := bufio.NewReader(os.Stdin)
	writecomand := bufio.NewWriter(client)
	readerclient := bufio.NewReader(client)
	defer client.Close()
	for {
		wg.Add(1)
		go otpr(readerclient, readcomand, writecomand, &wg)
		wg.Wait()
	}
}
