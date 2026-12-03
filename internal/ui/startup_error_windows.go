package ui

import "github.com/lxn/walk"

// ShowStartupError сообщает об ошибке собственного приложения, если его главное окно ещё не создано.
func ShowStartupError(err error) {
	walk.MsgBox(nil, "Complex · Ошибка запуска", "Не удалось запустить приложение Complex.\r\n\r\n"+err.Error(), walk.MsgBoxOK|walk.MsgBoxIconError)
}
