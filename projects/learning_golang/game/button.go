package main
// buttons holds every live button by name; currentButton is the highlighted one.
var (
	buttons       = make(map[string]*Button)
	currentButton *Button
)

type Button struct {
	row      int
	centered bool
	name     string
	text     string

	prev *Button
	next *Button

	onClick func()
}

func createButton(r int, c bool, n string, t string) *Button {
	newBtn := &Button{row: r, centered: c, name: n, text: t}
	buttons[n] = newBtn
	return newBtn
}

func deleteButton(n string) { delete(buttons, n) }

func (btn *Button) setOnClick(fn func()) { btn.onClick = fn }

func (btn *Button) btn_Next() *Button {
	if btn.next == nil {
		return btn
	}
	return btn.next
}

func (btn *Button) btn_Prev() *Button {
	if btn.prev == nil {
		return btn
	}
	return btn.prev
}

