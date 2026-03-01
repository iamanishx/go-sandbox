package sandbox

import (
	"fmt"
	"time"
)

type Config struct {
	Argc     int
	UID      int
	Hostname string
	MountDir string
	Args     []string
	Fd       int
}

func ChooseHostname() string {
	suits := []string{"swords", "wands", "pentacles", "cups"}
	minor := []string{
		"ace", "two", "three", "four", "five", "six", "seven", "eight",
		"nine", "ten", "page", "knight", "queen", "king",
	}
	major := []string{
		"fool", "magician", "high-priestess", "empress", "emperor",
		"hierophant", "lovers", "chariot", "strength", "hermit",
		"wheel", "justice", "hanged-man", "death", "temperance",
		"devil", "tower", "star", "moon", "sun", "judgment", "world",
	}

	now := time.Now().UnixNano()
	ix := now % 78

	if ix < int64(len(major)) {
		return fmt.Sprintf("%05x-%s", now/1e9, major[ix])
	}
	ix -= int64(len(major))
	return fmt.Sprintf("%05xc-%s-of-%s", now/1e9, minor[ix%14], suits[ix/14])
}
