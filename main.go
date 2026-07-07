package main

import (
	"fmt"
	"os"

	"github.com/hwangtate/todo-go/internal/cli"
	"github.com/hwangtate/todo-go/internal/todo"
)

func main() {
	os.Exit(run())
}

func run() int {
	store, err := todo.NewSQLiteStore("todo.db")
	if err != nil {
		fmt.Fprintln(os.Stderr, "저장소 초기화 실패:", err)
		return 1
	}
	defer store.Close()

	return cli.Run(store, os.Args[1:])
}
