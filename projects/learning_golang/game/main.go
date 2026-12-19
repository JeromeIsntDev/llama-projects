package main

import "github.com/eiannone/keyboard"

func init(){
	buttons = make(map[string]*Button);
	scenes = make(map[string]Scene);
	scenes["mainmenu"] = MenuScene{};
	scenes["template"] = TemplateScene{};
	currentScene = scenes["mainmenu"];
}

func main() {
	if err := keyboard.Open(); err != nil {
		panic(err)
	}
	defer keyboard.Close()

	currentScene.Init()
	GameState_Init()
	HideCursor()
	gameLoop()
}

func gameLoop() {
	for {
		clearFrame()
		printFrame()
		detectInput()

		if CurrentGameState == GS_Quit {
			break
		}
	}
}

