package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/hwangtate/todo-go/internal/todo"
)

func printTable(tasks []todo.Task) {
	if len(tasks) == 0 {
		fmt.Println("할 일이 없습니다. 🎉 (todo add \"제목\" 으로 추가)")
		return
	}
	// 탭으로 구분해 쓰면 Flush 시점에 열 폭을 자동 정렬해 준다
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 3, ' ', 0)
	defer w.Flush()
	fmt.Fprintln(w, "ID\t상태\t제목\t생성일")
	for _, t := range tasks {
		mark := "[ ]"
		if t.Done {
			mark = "[x]"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n",
			t.ID, mark, t.Title, t.CreatedAt.Format("2006-01-02 15:04"))
	}
}
