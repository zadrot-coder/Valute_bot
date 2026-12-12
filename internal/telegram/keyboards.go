package telegram

import (
	"gopkg.in/telebot.v3"
)

func MenuKeyboards() *telebot.ReplyMarkup {
	button := &telebot.ReplyMarkup{ResizeKeyboard: true}

	USDbutton := button.Text("Курс USD")
	KZTbutton := button.Text("Курс KZT")
	UAHbutton := button.Text("Курс UAH")
	BYNbutton := button.Text("Курс BYN")
	translation_valute := button.Text("👾Перевод валют")

	button.Reply(
		button.Row(USDbutton, KZTbutton),
		button.Row(UAHbutton, BYNbutton),
		button.Row(translation_valute),
	)

	return button
}
