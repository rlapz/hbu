package model

type TgUser struct {
	Id        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type TgChat struct {
	Id        int64  `json:"id"`
	IsForum   bool   `json:"is_forum"`
	Title     string `json:"title"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type TgMessage struct {
	Id      int64      `json:"message_id"`
	ReplyTo *TgMessage `json:"reply_to_message"`
	Text    string     `json:"text"`
	Chat    TgChat     `json:"chat"`
	From    *TgUser    `json:"from"`
}

type TgUpdate struct {
	UpdateId int64     `json:"update_id"`
	Message  TgMessage `json:"message"`
}
