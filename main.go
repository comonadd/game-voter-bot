package main

import (
	tele "gopkg.in/telebot.v4"
)

func NewDatabase(path string) (*DB, error) {
	return NewDB("./real_database.db")
}

func main() {
	Bot_Run(NewDatabase, tele.NewBot)
}
