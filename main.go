package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
)

func main() {

	speaker.Init(
		beep.SampleRate(44100),
		4410,
	)
	myApp := app.New()
	myApp.Settings().SetTheme(
		theme.DarkTheme(),
	)

	// Logo apps
	icon, err := fyne.LoadResourceFromPath("assets/logo.jpeg")

	if err == nil {
		myApp.SetIcon(icon)
	}

	window := myApp.NewWindow("Fyne Music")

	window.SetContent(makeUI(window))

	window.ShowAndRun()

}
