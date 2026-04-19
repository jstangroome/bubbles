package typedtable

import (
	"reflect"
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
)

var testCols = []Column{
	{Title: "col1", Width: 10},
	{Title: "col2", Width: 10},
	{Title: "col3", Width: 10},
}

type testRow struct {
	cols []string
}

func (r testRow) Columns() []string {
	return r.cols
}

func newTestRows(data [][]string) []testRow {
	rows := make([]testRow, len(data))
	for i, cols := range data {
		rows[i] = testRow{cols: cols}
	}
	return rows
}

func TestNew(t *testing.T) {
	tests := map[string]struct {
		opts []Option
		want Model[testRow]
	}{
		"Default": {
			want: Model[testRow]{
				// Default fields
				cursor: 0,
				viewport: viewport.New(
					viewport.WithWidth(0),
					viewport.WithHeight(20),
				),
				KeyMap: DefaultKeyMap(),
				Help:   help.New(),
				styles: DefaultStyles(),
			},
		},
		"WithColumns": {
			opts: []Option{
				WithColumns([]Column{
					{Title: "Foo", Width: 1},
					{Title: "Bar", Width: 2},
				}),
			},
			want: Model[testRow]{
				// Default fields
				cursor: 0,
				viewport: viewport.New(
					viewport.WithWidth(0),
					viewport.WithHeight(20),
				),
				KeyMap: DefaultKeyMap(),
				Help:   help.New(),
				styles: DefaultStyles(),

				// Modified fields
				cols: []Column{
					{Title: "Foo", Width: 1},
					{Title: "Bar", Width: 2},
				},
			},
		},
		"WithHeight": {
			opts: []Option{
				WithHeight(10),
			},
			want: Model[testRow]{
				// Default fields
				cursor: 0,
				KeyMap: DefaultKeyMap(),
				Help:   help.New(),
				styles: DefaultStyles(),

				// Modified fields
				// Viewport height is 1 less than the provided height when no header is present since lipgloss.Height adds 1
				viewport: viewport.New(
					viewport.WithWidth(0),
					viewport.WithHeight(9),
				),
			},
		},
		"WithWidth": {
			opts: []Option{
				WithWidth(10),
			},
			want: Model[testRow]{
				// Default fields
				cursor: 0,
				KeyMap: DefaultKeyMap(),
				Help:   help.New(),
				styles: DefaultStyles(),

				// Modified fields
				// Viewport height is 1 less than the provided height when no header is present since lipgloss.Height adds 1
				viewport: viewport.New(
					viewport.WithWidth(10),
					viewport.WithHeight(20),
				),
			},
		},
		"WithFocused": {
			opts: []Option{
				WithFocused(true),
			},
			want: Model[testRow]{
				// Default fields
				cursor: 0,
				viewport: viewport.New(
					viewport.WithWidth(0),
					viewport.WithHeight(20),
				),
				KeyMap: DefaultKeyMap(),
				Help:   help.New(),
				styles: DefaultStyles(),

				// Modified fields
				focus: true,
			},
		},
		"WithStyles": {
			opts: []Option{
				WithStyles(Styles{}),
			},
			want: Model[testRow]{
				// Default fields
				cursor: 0,
				viewport: viewport.New(
					viewport.WithWidth(0),
					viewport.WithHeight(20),
				),
				KeyMap: DefaultKeyMap(),
				Help:   help.New(),

				// Modified fields
				styles: Styles{},
			},
		},
		"WithKeyMap": {
			opts: []Option{
				WithKeyMap(KeyMap{}),
			},
			want: Model[testRow]{
				// Default fields
				cursor: 0,
				viewport: viewport.New(
					viewport.WithWidth(0),
					viewport.WithHeight(20),
				),
				Help:   help.New(),
				styles: DefaultStyles(),

				// Modified fields
				KeyMap: KeyMap{},
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			tc.want.UpdateViewport()

			got := New[testRow](tc.opts...)

			// NOTE(@andreynering): Funcs have different references, so we need
			// to clear them out to compare the structs.
			tc.want.viewport.LeftGutterFunc = nil
			got.viewport.LeftGutterFunc = nil

			if !reflect.DeepEqual(tc.want, got) {
				t.Errorf("\n\nwant %v\n\ngot %v", tc.want, got)
			}
		})
	}
}

func TestModel_RenderRow(t *testing.T) {
	tests := []struct {
		name     string
		table    *Model[testRow]
		expected string
	}{
		{
			name: "simple row",
			table: &Model[testRow]{
				rows:   []testRow{{cols: []string{"Foooooo", "Baaaaar", "Baaaaaz"}}},
				cols:   testCols,
				styles: Styles{Cell: lipgloss.NewStyle()},
			},
			expected: "Foooooo   Baaaaar   Baaaaaz   ",
		},
		{
			name: "simple row with truncations",
			table: &Model[testRow]{
				rows:   []testRow{{cols: []string{"Foooooooooo", "Baaaaaaaaar", "Quuuuuuuuux"}}},
				cols:   testCols,
				styles: Styles{Cell: lipgloss.NewStyle()},
			},
			expected: "Foooooooo…Baaaaaaaa…Quuuuuuuu…",
		},
		{
			name: "simple row avoiding truncations",
			table: &Model[testRow]{
				rows:   []testRow{{cols: []string{"Fooooooooo", "Baaaaaaaar", "Quuuuuuuux"}}},
				cols:   testCols,
				styles: Styles{Cell: lipgloss.NewStyle()},
			},
			expected: "FoooooooooBaaaaaaaarQuuuuuuuux",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			row := tc.table.renderRow(0)
			if row != tc.expected {
				t.Fatalf("\n\nWant: \n%s\n\nGot:  \n%s\n", tc.expected, row)
			}
		})
	}
}

func TestModel_RenderRow_AnsiWidth(t *testing.T) {
	value := "\x1b[31mABCDEFGH\x1b[0m"
	table := &Model[testRow]{
		rows:   []testRow{{cols: []string{value}}},
		cols:   []Column{{Title: "col1", Width: 8}},
		styles: Styles{Cell: lipgloss.NewStyle()},
	}

	got := ansi.Strip(table.renderRow(0))
	want := "ABCDEFGH"
	if got != want {
		t.Fatalf("\n\nWant: \n%s\n\nGot:  \n%s\n", want, got)
	}
}

func TestTableAlignment(t *testing.T) {
	t.Run("No border", func(t *testing.T) {
		biscuits := New[testRow](
			WithWidth(59),
			WithHeight(5),
			WithColumns([]Column{
				{Title: "Name", Width: 25},
				{Title: "Country of Origin", Width: 16},
				{Title: "Dunk-able", Width: 12},
			}),
		)
		biscuits.SetRows([]testRow{
			{cols: []string{"Chocolate Digestives", "UK", "Yes"}},
			{cols: []string{"Tim Tams", "Australia", "No"}},
			{cols: []string{"Hobnobs", "UK", "Yes"}},
		})
		got := ansiStrip(biscuits.View())
		golden.RequireEqual(t, []byte(got))
	})
	t.Run("With border", func(t *testing.T) {
		baseStyle := lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240"))

		s := DefaultStyles()
		s.Header = s.Header.
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			BorderBottom(true).
			Bold(false)

		biscuits := New[testRow](
			WithWidth(59),
			WithHeight(5),
			WithColumns([]Column{
				{Title: "Name", Width: 25},
				{Title: "Country of Origin", Width: 16},
				{Title: "Dunk-able", Width: 12},
			}),
			WithStyles(s),
		)
		biscuits.SetRows([]testRow{
			{cols: []string{"Chocolate Digestives", "UK", "Yes"}},
			{cols: []string{"Tim Tams", "Australia", "No"}},
			{cols: []string{"Hobnobs", "UK", "Yes"}},
		})
		got := ansiStrip(baseStyle.Render(biscuits.View()))
		golden.RequireEqual(t, []byte(got))
	})
}

func ansiStrip(s string) string {
	// Replace all \r\n with \n
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return ansi.Strip(s)
}

func TestCursorNavigation(t *testing.T) {
	tests := map[string]struct {
		rows   []testRow
		action func(*Model[testRow])
		want   int
	}{
		"New": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
			}),
			action: func(_ *Model[testRow]) {},
			want:   0,
		},
		"MoveDown": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.MoveDown(2)
			},
			want: 2,
		},
		"MoveUp": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.cursor = 3
				t.MoveUp(2)
			},
			want: 1,
		},
		"GotoBottom": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.GotoBottom()
			},
			want: 3,
		},
		"GotoTop": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.cursor = 3
				t.GotoTop()
			},
			want: 0,
		},
		"SetCursor": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.SetCursor(2)
			},
			want: 2,
		},
		"MoveDown with overflow": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.MoveDown(5)
			},
			want: 3,
		},
		"MoveUp with overflow": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.cursor = 3
				t.MoveUp(5)
			},
			want: 0,
		},
		"Blur does not stop movement": {
			rows: newTestRows([][]string{
				{"r1"},
				{"r2"},
				{"r3"},
				{"r4"},
			}),
			action: func(t *Model[testRow]) {
				t.Blur()
				t.MoveDown(2)
			},
			want: 2,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			table := New[testRow](WithColumns(testCols))
			table.SetRows(tc.rows)
			tc.action(&table)

			if table.Cursor() != tc.want {
				t.Errorf("want %d, got %d", tc.want, table.Cursor())
			}
		})
	}
}

func TestModel_SetRows(t *testing.T) {
	table := New[testRow](WithColumns(testCols))

	if len(table.rows) != 0 {
		t.Fatalf("want 0, got %d", len(table.rows))
	}

	table.SetRows(newTestRows([][]string{
		{"r1"},
		{"r2"},
	}))

	if len(table.rows) != 2 {
		t.Fatalf("want 2, got %d", len(table.rows))
	}

	want := newTestRows([][]string{
		{"r1"},
		{"r2"},
	})
	if !reflect.DeepEqual(table.rows, want) {
		t.Fatalf("\n\nwant %v\n\ngot %v", want, table.rows)
	}
}

func TestModel_SetColumns(t *testing.T) {
	table := New[testRow]()

	if len(table.cols) != 0 {
		t.Fatalf("want 0, got %d", len(table.cols))
	}

	table.SetColumns([]Column{{Title: "Foo"}, {Title: "Bar"}})

	if len(table.cols) != 2 {
		t.Fatalf("want 2, got %d", len(table.cols))
	}

	want := []Column{{Title: "Foo"}, {Title: "Bar"}}
	if !reflect.DeepEqual(table.cols, want) {
		t.Fatalf("\n\nwant %v\n\ngot %v", want, table.cols)
	}
}

func TestModel_View(t *testing.T) {
	tests := map[string]struct {
		modelFunc func() Model[testRow]
		skip      bool
	}{
		"Empty": {
			modelFunc: func() Model[testRow] {
				return New[testRow](
					WithWidth(60),
					WithHeight(21),
				)
			},
		},
		"Single row and column": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(27),
					WithHeight(21),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives"},
				}))
				return m
			},
		},
		"Multiple rows and columns": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(59),
					WithHeight(21),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m
			},
		},
		// TODO(fix): since the table height is tied to the viewport height, adding vertical padding to the headers' height directly increases the table height.
		"Extra padding": {
			modelFunc: func() Model[testRow] {
				s := DefaultStyles()
				s.Header = lipgloss.NewStyle().Padding(2, 2)
				s.Cell = lipgloss.NewStyle().Padding(2, 2)

				m := New[testRow](
					WithWidth(60),
					WithHeight(10),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
					WithStyles(s),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m
			},
		},
		"No padding": {
			modelFunc: func() Model[testRow] {
				s := DefaultStyles()
				s.Header = lipgloss.NewStyle()
				s.Cell = lipgloss.NewStyle()

				m := New[testRow](
					WithWidth(53),
					WithHeight(10),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
					WithStyles(s),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m
			},
		},
		// TODO(?): the total height is modified with bordered headers, however not with bordered cells. Is this expected/desired?
		"Bordered headers": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(59),
					WithHeight(23),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
					WithStyles(Styles{
						Header: lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()),
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m

			},
		},
		// TODO(fix): Headers are not horizontally aligned with cells due to the border adding width to the cells.
		"Bordered cells": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(59),
					WithHeight(21),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
					WithStyles(Styles{
						Cell: lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()),
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m

			},
		},
		"Height greater than rows": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(59),
					WithHeight(6),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m

			},
		},
		"Height less than rows": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(59),
					WithHeight(2),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m

			},
		},
		// TODO(fix): spaces are added to the right of the viewport to fill the width, but the headers end as though they are not aware of the width.
		"Width greater than columns": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(80),
					WithHeight(21),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m
			},
		},
		// TODO(fix): Setting the table width does not affect the total headers' width. Cells are wrapped.
		// 	Headers are not affected. Truncation/resizing should match lipgloss.table functionality.
		"Width less than columns": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(30),
					WithHeight(15),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}))
				return m

			},
			skip: true,
		},
		"Modified viewport height": {
			modelFunc: func() Model[testRow] {
				m := New[testRow](
					WithWidth(59),
					WithHeight(15),
					WithColumns([]Column{
						{Title: "Name", Width: 25},
						{Title: "Country of Origin", Width: 16},
						{Title: "Dunk-able", Width: 12},
					}),
				)
				m.SetRows(newTestRows([][]string{
					{"Chocolate Digestives", "UK", "Yes"},
					{"Tim Tams", "Australia", "No"},
					{"Hobnobs", "UK", "Yes"},
				}),
				)

				m.viewport.SetHeight(2)

				return m
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if tc.skip {
				t.Skip()
			}

			table := tc.modelFunc()

			got := ansi.Strip(table.View())

			golden.RequireEqual(t, []byte(got))
		})
	}
}

// TODO: Fix table to make this test will pass.
func TestModel_View_CenteredInABox(t *testing.T) {
	t.Skip()

	boxStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		Align(lipgloss.Center)

	table := New[testRow](
		WithHeight(6),
		WithWidth(80),
		WithColumns([]Column{
			{Title: "Name", Width: 25},
			{Title: "Country of Origin", Width: 16},
			{Title: "Dunk-able", Width: 12},
		}),
	)
	table.SetRows(newTestRows([][]string{
		{"Chocolate Digestives", "UK", "Yes"},
		{"Tim Tams", "Australia", "No"},
		{"Hobnobs", "UK", "Yes"},
	}))
	tableView := ansi.Strip(table.View())
	got := boxStyle.Render(tableView)

	golden.RequireEqual(t, []byte(got))
}
