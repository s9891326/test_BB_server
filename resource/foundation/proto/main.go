package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
)

// go run main.go
func main() {

	// os.RemoveAll("./platform/go")
	os.MkdirAll("./platform/go", os.ModePerm)

	cmd := exec.Command("protoc",
		"--proto_path=./platform/pb",
		"--go_out=./platform/go",
		"--go_opt=paths=source_relative",
		"--go-grpc_out=./platform/go",
		"--go-grpc_opt=paths=source_relative",
		"./platform/pb/*",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("Output:", stdout.String())
	fmt.Println("Error Output:\n", stderr.String())

}
