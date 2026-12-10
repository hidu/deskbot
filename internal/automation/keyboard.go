package automation

import (
	"log"

	"github.com/go-vgo/robotgo"
)

type Keyboard struct {
}

func (kb Keyboard) Type(text string) error {
	err := robotgo.TypeStr(text)
	log.Printf("Keyboard.Type %q, err=%v", text, err)
	return err
}

func (kb Keyboard) TypeDelay(text string, delay int) error {
	err := robotgo.TypeDelay(text, delay)
	log.Printf("Keyboard.TypeDelay %q, delay=%d", text, delay)
	return err
}

func (kb Keyboard) Tap(key string, args ...interface{}) error {
	err := robotgo.KeyTap(key, args...)
	log.Printf("Keyboard.Tap %q %v", key, args)
	return err
}
func (kb Keyboard) Up(key string, args ...interface{}) error {
	err := robotgo.KeyUp(key, args...)
	log.Printf("Keyboard.Up %q %v", key, args)
	return err
}

func (kb Keyboard) Down(key string, args ...interface{}) error {
	err := robotgo.KeyDown(key, args...)
	log.Printf("Keyboard.Down %q %v", key, args)
	return err
}
