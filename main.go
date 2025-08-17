package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/rlapz/hbu/config"
	"github.com/rlapz/hbu/handler"
	"github.com/rlapz/hbu/model"
)

func handleUpdate(upd *model.TgUpdate) {
}

func main() {
	var cfg config.Config
	err := cfg.LoadFromFileJson("./config.json")
	if err != nil {
		log.Fatalln(err)
		return
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		secret := r.Header.Get("X-Telegram-Bot-Api-Secret-Token")
		if secret != cfg.SecretKey {
			http.Error(w, "Bad request", http.StatusBadRequest)
			log.Println("Invalid secret-key")
			return
		}

		ctype := r.Header.Get("Content-Type")
		if ctype != "application/json" {
			http.Error(w, "Bad request", http.StatusBadRequest)
			log.Println("Invalid content-type")
			return
		}
		defer r.Body.Close()

		fmt.Fprintf(w, "ok")

		upd := new(model.TgUpdate)
		err := json.NewDecoder(r.Body).Decode(upd)
		if err != nil {
			log.Println(err)
			return
		}

		go handler.HandleUpdate(upd)
	})

	err = http.ListenAndServe(":8008", nil)
	if err != nil {
		log.Fatalln(err)
	}
}
