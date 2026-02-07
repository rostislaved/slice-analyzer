package sliceanalyzer

import (
	"fmt"
	"os"
	"unsafe"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

func Print[T any](slice []T, comment ...string) {
	if len(comment) > 0 {
		fmt.Println(comment)
	}

	printTableSlice(slice)
	pritTableInfo(slice)

	fmt.Println()
}

func printTableSlice[T any](slice []T) {
	array := slice[:cap(slice)]

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.Style().Format.RowAlign = text.AlignCenter

	var arrayAny []any
	var sliceAny []any
	var indexesAny []any

	for i, element := range array {
		e := fmt.Sprintf("%v", element)
		if i+1 > len(slice) {
			sliceAny = append(sliceAny, "▒")
		} else {
			sliceAny = append(sliceAny, e)
		}

		arrayAny = append(arrayAny, e)
		indexesAny = append(indexesAny, i)
	}

	t.AppendRows([]table.Row{
		append([]any{"slice"}, sliceAny...),
	})

	t.AppendRows([]table.Row{
		append([]any{"array"}, arrayAny...),
	})

	t.AppendRows([]table.Row{
		append([]any{"index"}, indexesAny...),
	})

	t.Render()
}

func pritTableInfo[T any](slice []T) {
	baseArrayPtr := getBaseArrayPtr(slice)

	info := table.NewWriter()
	info.SetOutputMirror(os.Stdout)
	info.SetStyle(table.StyleLight)
	info.Style().Format.RowAlign = text.AlignCenter

	info.AppendRows([]table.Row{
		{"pointer", fmt.Sprintf("%v", baseArrayPtr)},
		{"pointer dec", fmt.Sprintf("%d", baseArrayPtr)},
		{"len", len(slice)},
		{"cap", cap(slice)},
	})

	info.Render()
}

func getBaseArrayPtr[T any](slice []T) unsafe.Pointer {
	type sliceType struct {
		ptr unsafe.Pointer
		len uint64
		cap uint64
	}

	ptr := (*sliceType)(unsafe.Pointer(&slice)).ptr

	return ptr
}

func getSliceAsText[T any](slice []T) string {
	sliceText := "["

	array := slice[:cap(slice)]

	for i, element := range array {
		if i != 0 {
			sliceText += " "
		}

		sliceText += fmt.Sprintf("%v", element)

		if i+1 == len(slice) {
			sliceText += " |"
		}
	}

	sliceText += "]"

	return sliceText
}
