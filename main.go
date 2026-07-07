package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hwangtate/todo-go/internal/cli"
	"github.com/hwangtate/todo-go/internal/todo"
)

func main() {
	os.Exit(run())
}

func run() int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "홈 디렉터리 확인 실패:", err)
		return 1
	}
	store, err := todo.NewSQLiteStore(filepath.Join(home, ".todo.db"))
	if err != nil {
		fmt.Println(os.Stderr, "저장소 초기화 실패:", err)
		return 1
	}
	defer store.Close()

	return cli.Run(store, os.Args[1:])
}
