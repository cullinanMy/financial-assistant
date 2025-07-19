package model

type Button struct {
	Name    string `db:"name"`
	Content string `db:"content"`
}

const (
	MenuWebUp       = "Veb up"
	MenuCommunicate = "Boglanish"
	MenuAboutUs     = "Haqida"
)
