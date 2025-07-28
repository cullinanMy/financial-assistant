package sqlite

import (
	"fmt"

	"github.com/pocketbase/dbx"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
)

type ButtonSqlite struct {
	db dbx.Builder
}

func (b *ButtonSqlite) Get(name string, chatid string) (string, error) {
	var language string

	err := b.db.
		Select("language").
		From(model.UsersCollection).
		Where(dbx.NewExp("chatId = {:chatid}", dbx.Params{"chatid": chatid})).
		Row(&language)

	if err != nil || language == "" {
		fmt.Printf("Language not found for chatID %s, using default\n", chatid)
		language = "uz"
	}

	var content string
	query := fmt.Sprintf("SELECT %s FROM %s WHERE name = {:name}", language, model.ButtonsCollectionName)

	err = b.db.NewQuery(query).
		Bind(dbx.Params{"name": name}).
		Row(&content)

	if err != nil || content == "" {
		fmt.Printf("Button not found for name=%s, lang=%s: %v\n", name, language, err)
		return name, nil
	}

	return content, nil
}

func (b *ButtonSqlite) GetText(name string, chatid string) (string, error) {
	var language string

	err := b.db.
		Select("language").
		From(model.UsersCollection).
		Where(dbx.NewExp("chatId = {:chatid}", dbx.Params{"chatid": chatid})).
		Row(&language)

	if err != nil || language == "" {
		fmt.Printf("Language not found for chatID %s, using default\n", chatid)
		language = "uz"
	}
	fmt.Println(language)
	var content string
	query := fmt.Sprintf("SELECT %s FROM %s WHERE name = {:name}", language, model.TextsCollectionName)

	err = b.db.NewQuery(query).
		Bind(dbx.Params{"name": name}).
		Row(&content)

	if err != nil || content == "" {
		fmt.Printf("Button not found for name=%s, lang=%s: %v\n", name, language, err)
		return "", nil
	}

	return content, nil
}

func NewButton(db dbx.Builder) *ButtonSqlite {
	return &ButtonSqlite{
		db: db,
	}
}
