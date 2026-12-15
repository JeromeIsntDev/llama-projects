package main

import (
	"fmt"
	"strings"
	_ "time"
	"github.com/eiannone/keyboard"
)

// Screen Variables
const screenWidth = 80;
const screenHeight = 26;

var scenes map [string] Scene;
var currentScene Scene;

// Screen Buffers
var screenRows [screenHeight - 2]string;

// ================ UI ================= //
var buttons map [string]*Button;
var currentButton *Button;
// =============== !UI ================= //

func init(){
	buttons = make(map[string]*Button);
	scenes = make(map[string]Scene);
	scenes["mainmenu"] = MenuScene{};
	scenes["template"] = TemplateScene{};
	currentScene = scenes["mainmenu"];
}

func main(){
	if err := keyboard.Open(); err != nil {
        panic(err)
    }
    defer keyboard.Close()

	currentScene.Init();

	GameState_Init();
	HideCursor();
	gameLoop();
}

func gameLoop(){
	for {
		clearFrame();
		printFrame();
		detectInput();

		if CurrentGameState == GS_Quit { break; }
	}
}


// ================ Text ================= //

func setRowText(row int, text string, isCentered bool, isHighlighted bool) {
	// check row within bounds
	if 	(row < 0) || (row >= len(screenRows)) {
		return;
	}
	padding, left := 0, 0;
	if isCentered {
    	padding = screenWidth - len(text)
    	if padding <= 0 { return }
    	left = padding / 2;
	}
	if isHighlighted {
		text = "\033[1m\033[4m" + text + "\033[0m";
	}
	text = strings.Repeat(" ", left) + text;
	// Ensure we don't exceed screen width
	if len(text) > screenWidth {
		text = text[:screenWidth]
	} else {
		text = text + strings.Repeat(" ", screenWidth - len(text))
	}
	screenRows[row] = text;
}

func printBorder(){
	fmt.Println(strings.Repeat("=", screenWidth));
}

func HideCursor() {
    fmt.Print("\033[?25l");
}


func printFrame() {
	// Top Border
	printBorder();
	//Bottom Border
	defer printBorder();

	for _, btn := range buttons {
		if btn == currentButton {
			setRowText(btn.row, btn.text, btn.centered, true);
		} else {
			setRowText(btn.row, btn.text, btn.centered, false);
		}
	}

	for i := 0; i < len(screenRows); i++ {
        fmt.Println(screenRows[i]);
    }
}

func clearFrame(){
	fmt.Printf("\033[%dD", screenWidth);
	fmt.Printf("\033[%dA", screenHeight);
}

func clearRow(row int) {
	screenRows[row] = strings.Repeat(" ", screenWidth);
}

func detectInput() {
        // Capture a key event
    _, key, err := keyboard.GetKey()
    if err != nil {
        panic(err);
    }

        // Handle different key events
    switch {
    case key == keyboard.KeyArrowUp:
		currentButton = currentButton.btn_Prev();
    case key == keyboard.KeyArrowDown:
		currentButton = currentButton.btn_Next();
	case key == keyboard.KeyEsc:
		CurrentGameState = GS_Quit;
	case key == keyboard.KeyEnter:
		if currentButton.onClick != nil { currentButton.onClick(); }
    default:
        // Handle other keys if needed
        // fmt.Printf("Key pressed: %c\n", char)
    }
}

