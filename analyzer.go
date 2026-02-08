package sliceanalyzer

import (
	"fmt"
	"os"
	"sync"
	"unsafe"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

func Print[T any](slice []T, comment ...string) {
	if len(comment) > 0 {
		fmt.Println(comment)
	}

	printTableSlice(slice)
	printTableInfo(slice)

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

func printTableInfo[T any](slice []T) {
	baseArrayPtr := getBaseArrayPtr(slice)

	start := uintptr(baseArrayPtr)

	var zero T
	elemSize := unsafe.Sizeof(zero)
	end := start + uintptr(cap(slice))*elemSize

	markStart := markForIndex(start)
	markEnd := markForIndex(end)

	info := table.NewWriter()
	info.SetOutputMirror(os.Stdout)
	info.SetStyle(table.StyleLight)
	info.Style().Format.RowAlign = text.AlignCenter

	layout := "0x%x (%d) %s"

	startCell := fmt.Sprintf(layout, start, start, markStart)
	endCell := fmt.Sprintf(layout, end, end, markEnd)

	noBreakSpace := "\u00A0"

	info.AppendRows([]table.Row{
		{"start pointer hex (dec)", startCell},
		{noBreakSpace + "end pointer hex (dec)", endCell},
	})

	info.AppendRows([]table.Row{
		{"len", len(slice)},
		{"cap", cap(slice)},
	})

	info.Render()
}

var (
	backingIdxByEnd = map[uintptr]int{}
	backingSeq      int
	backingMu       sync.Mutex
)

func backingIndex(end uintptr) int {
	backingMu.Lock()
	defer backingMu.Unlock()

	idx, ok := backingIdxByEnd[end]
	if ok {
		return idx
	}

	backingSeq++
	backingIdxByEnd[end] = backingSeq

	return backingSeq
}

func markForIndex(ptr uintptr) string {
	colors := []text.Colors{
		{text.FgRed},
		{text.FgGreen},
		{text.FgYellow},
		{text.FgBlue},
		{text.FgMagenta},
		{text.FgCyan},
		{text.FgHiRed},
		{text.FgHiGreen},
		{text.FgHiYellow},
		{text.FgHiBlue},
	}

	idx := backingIndex(ptr)

	colorIdx := (idx - 1) % len(colors)

	c := colors[colorIdx]

	mark := c.Sprint(fmt.Sprintf("%s id%d", "●", idx))

	return mark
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
