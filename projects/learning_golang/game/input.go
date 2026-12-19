package main

import "github.com/eiannone/keyboard"

func detectInput() {
	_, key, err := keyboard.GetKey()
	if err != nil {
		panic(err)
	}

	switch key {
	case keyboard.KeyArrowUp:
		currentButton = currentButton.btn_Prev()
	case keyboard.KeyArrowDown:
		currentButton = currentButton.btn_Next()
	case keyboard.KeyEsc:
		CurrentGameState = GS_Quit
	case keyboard.KeyEnter:
		if currentButton.onClick != nil {
			currentButton.onClick()
		}
	}
}

