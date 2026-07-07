package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/hwangtate/todo-go/internal/todo"
)

const usage = `사용법: todo <명령> [인자]
명령:
	add <제목> 할 일 추가
	list [--all] 목록 보기 (--all: 완료 포함)
	done <id> 완료 처리`

var errUsage = errors.New("사용법 오류")

func Run(store todo.Store, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	ctx := context.Background()

	var err error
	switch cmd := args[0]; cmd {
	case "add":
		err = cmdAdd(ctx, store, args[1:])
	case "list":
		err = cmdList(ctx, store, args[1:])
	case "done":
		err = cmdSetDone(ctx, store, args[1:])
	case "rm":
		err = cmdRemove(ctx, store, args[1:])
	default:
		fmt.Fprintf(os.Stderr, "알 수 없는 명령 %q\n%s\n", cmd, usage)
		return 2
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		if errors.Is(err, errUsage) {
			return 2
		}
		return 1
	}
	return 0

}

func cmdAdd(ctx context.Context, s todo.Store, args []string) error {
	title := strings.TrimSpace(strings.Join(args, " "))
	if title == "" {
		return fmt.Errorf("%w: 제목이 필요합니다 (todo add \"제목\")", errUsage)
	}

	t, err := s.Add(ctx, title)
	if err != nil {
		return err
	}

	fmt.Printf("✔ 추가됨 #%d: %s\n", t.ID, t.Title)
	return nil
}

func cmdList(ctx context.Context, s todo.Store, args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	all := fs.Bool("all", false, "완료된 항목 표시")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	tasks, err := s.List(ctx, *all)
	if err != nil {
		return err
	}
	printTable(tasks)
	return nil
}

func parseID(args []string, cmd string) (int64, error) {
	if len(args) != 1 {
		return 0, fmt.Errorf("%w: todo %s <id>", errUsage, cmd)
	}
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: 올바른 ID가 아님 %q", errUsage, args[0])
	}
	return id, nil
}

func cmdSetDone(ctx context.Context, s todo.Store, args []string) error {
	id, err := parseID(args, "done")
	if err != nil {
		return err
	}
	if err := s.MarkDone(ctx, id); err != nil {
		return err
	}
	fmt.Printf("✔ 완료 처리: #%d\n", id)
	return nil
}

func cmdRemove(ctx context.Context, s todo.Store, args []string) error {
	id, err := parseID(args, "rm")
	if err != nil {
		return err
	}
	if err := s.Delete(ctx, id); err != nil {
		return err
	}
	fmt.Printf("✔ 삭제됨: #%d\n", id)
	return nil
}
