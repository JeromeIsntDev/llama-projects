package main

type TemplateScene struct {
}

func (tmpSn TemplateScene) Init() {
	setRowText(0, "This is a template scene", true, false);

	backBtn := createButton(13, true, "button_back", "Back");
	backBtn.setOnClick(func(){
		changeScene("mainmenu");
	});

	currentButton = backBtn;
}

func (tmpSn TemplateScene) Enter(){}
func (tmpSn TemplateScene) Update(){}
func (tmpSn TemplateScene) Exit(){}
