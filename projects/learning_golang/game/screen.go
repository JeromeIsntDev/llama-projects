package main

import (
	"fmt"
	"strings"
)

const (
	screenWidth  = 80
	screenHeight = 26
)

// screenRows is the render buffer; rows between the two borders.
var screenRows [screenHeight - 2]string

func setRowText(row int, text string, isCentered bool, isHighlighted bool) {
	if row < 0 || row >= len(screenRows) {
		return
	}

	padding, left := 0, 0
	if isCentered {
		padding = screenWidth - len(text)
		if padding <= 0 {
			return
		}
		left = padding / 2
	}
	if isHighlighted {
		text = "\033[1m\033[4m" + text + "\033[0m"
	}

	screenRows[row] = strings.Repeat(" ", left) + text
}

func printBorder() { fmt.Println(strings.Repeat("=", screenWidth)) }

func HideCursor() { fmt.Print("\033[?25l") }

func printFrame() {
	printBorder()        // top border
	defer printBorder()  // bottom border

	for _, btn := range buttons {
		if btn == currentButton {
			setRowText(btn.row, btn.text, btn.centered, true)
		} else {
			setRowText(btn.row, btn.text, btn.centered, false)
		}
	}

	for i := range screenRows {
		fmt.Println("\033[2K", screenRows[i])
	}
}

func clearFrame() {
	fmt.Printf("\033[%dD", screenWidth)
	fmt.Printf("\033[%dA", screenHeight)
}

func clearRow(row int) { screenRows[row] = strings.Repeat(" ", screenWidth) }

