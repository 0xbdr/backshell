package main

import (
	"bufio"
	"io"
	"os"
	"os/exec"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	cmd := exec.Command("sh")
	in, err := cmd.StdinPipe()
	out, err := cmd.StdoutPipe()
	er, err := cmd.StderrPipe()
	check(err)
	err = cmd.Start()
	check(err)
	go io.Copy(os.Stdout, out)
	go io.Copy(os.Stderr, er)
	for {
		buf := bufio.NewReader(os.Stdin)
		line, _, err := buf.ReadLine()
		check(err)
		in.Write(line)
		in.Write([]byte("\n"))
	}
}
