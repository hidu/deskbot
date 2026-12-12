package helper

import (
	"strings"

	"github.com/egoist/mygo"
)

func IsChinese() bool {
	return strings.HasPrefix(mygo.App.Locale(), "zh-")
}

func Text(zh, en string) string {
	if IsChinese() {
		return zh
	}
	return en
}

func Notify(title, msg string) {
	n := mygo.NewNotification(mygo.NotificationOptions{
		Title: title,
		Body:  msg,
	})
	n.Show()
}
