package main

func changeScene(scn string) {
	clearRows();
	scenes[scn]();
}

func setMenu(){
	setRowText(0, "Welcome to {insert name}!", true, false);
	
	playBtn := createButton(12, true, "button_play", "Play");
	setngsBtn := createButton(13, true, "button_settings", "Settings");
	qtBtn := createButton(14, true, "button_quit", "Quit");

	playBtn.prev = qtBtn;
	playBtn.next = setngsBtn;

	setngsBtn.prev = playBtn;
	setngsBtn.next = qtBtn;

	qtBtn.prev = setngsBtn;
	qtBtn.next = playBtn;

	currentButton = playBtn;
}

func setTemplate() {
	setRowText(0, "This is a template scene", true, false);
}
