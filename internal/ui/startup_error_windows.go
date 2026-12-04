package ui

import "github.com/lxn/walk"

// ShowStartupError сообщает об ошибке собственного приложения, если его главное окно ещё не создано.
func ShowStartupError(err error) {
	walk.MsgBox(nil, brand+" · Ошибка запуска", "Не удалось запустить "+brand+".\r\n\r\n"+err.Error(), walk.MsgBoxOK|walk.MsgBoxIconError)
}
