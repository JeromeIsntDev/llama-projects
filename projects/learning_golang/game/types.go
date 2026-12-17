package main

type Button struct {
	row int;
	centered bool;
	name string;
	text string;

	prev *Button;
	next *Button;

	onClick func();
}

func createButton(r int, c bool, n string, t string) *Button {
	newS := new(Button { row: r, centered: c, name: n, text: t });
	buttons[n] = newS;
	return newS;
}

func (btn* Button) setOnClick(fn func()) {
	btn.onClick = fn;
}

func deleteButton(n string) {
	delete(buttons, n);
}

func (btn *Button)btn_Next() *Button {
	if nil == btn.next { return btn; }
	return btn.next;
}

func (btn *Button)btn_Prev() *Button {
	if nil == btn.prev { return btn; }
	return btn.prev;
}
