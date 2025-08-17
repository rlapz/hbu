package handler

import (
	"log"

	"github.com/rlapz/hbu/model"
)

func HandleUpdate(u *model.TgUpdate) {
	log.Printf("%+v\n", u)
}
