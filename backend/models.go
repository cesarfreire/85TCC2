package main

import "time"

type Agendamento struct {
	ID        int       `json:"id"`
	Nome      string    `json:"nome"`
	Data      string    `json:"data"`
	Hora      string    `json:"hora"`
	Descricao string    `json:"descricao"`
	CreatedAt time.Time `json:"created_at"`
}
