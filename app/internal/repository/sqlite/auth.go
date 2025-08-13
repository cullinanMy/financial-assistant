package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"log"


	"github.com/pocketbase/dbx"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
)

type AuthorizationSqlite struct {
	db dbx.Builder
}

func (b *AuthorizationSqlite) UserExist(chatID string) (*model.User, error) {
	var user model.User
	queryStr := fmt.Sprintf(`
		SELECT id, email, password, chatId, name, phone, verified, language,messages
        FROM %s
        WHERE chatId = {:chatId}`, model.UsersCollection)

	err := b.db.NewQuery(queryStr).
		Bind(dbx.Params{
			"chatId": chatID,
		}).One(&user)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Printf("UserExist: user not found for chatID: %s\n", chatID)
			return nil, nil
		}
		fmt.Printf("UserExist: query error: %v\n", err)
		return nil, err
	}

	fmt.Printf("UserExist(%s): found user %s\n", chatID, user.Name)
	return &user, nil
}

func (b *AuthorizationSqlite) UpdateUserField(chatID string, field string, value interface{}) error {
	allowedFields := map[string]bool{
		"email":           true,
		"password":        true,
		"tokenKey":        true,
		"emailVisibility": true,
		"verified":        true,
		"name":            true,
		"language":        true,
		"phone":           true,
		"isPaid":          true,
		"messages":    true,
	}
	if value == "" {
		fmt.Printf("value is ampty\n")
		return nil
	}
	if !allowedFields[field] {
		return fmt.Errorf("invalid field: %s", field)
	}

	if field == "language" {
		validLanguages := map[string]bool{"uz": true, "ru": true}
		if strVal, ok := value.(string); !ok || !validLanguages[strVal] {
			return fmt.Errorf("invalid language value: %v", value)
		}
	}

	var valueStr string
	if field == "location" {
		strVal, ok := value.(string)
		if !ok {
			return fmt.Errorf("location field must be a string, got %T", value)
		}
		valueStr = strVal
	} else {
		valueStr = fmt.Sprintf("%v", value)
	}

	queryStr := fmt.Sprintf(`
        UPDATE %s
        SET %s = {:value}
        WHERE chatId = {:chatId}`, "users", field)

	result, err := b.db.NewQuery(queryStr).
		Bind(dbx.Params{
			"chatId": chatID,
			"value":  valueStr,
		}).Execute()

	if err != nil {
		log.Printf("UpdateUserField: query error for chatID %s, field %s: %v", chatID, field, err)
		return fmt.Errorf("failed to execute query: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("UpdateUserField: error getting rows affected for chatID %s: %v", chatID, err)
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		log.Printf("UpdateUserField: no user found for chatID %s", chatID)
		return sql.ErrNoRows
	}

	log.Printf("UpdateUserField: updated field %s for chatID %s", field, chatID)
	return nil
}


func NewAuthorization(db dbx.Builder) *AuthorizationSqlite {
	return &AuthorizationSqlite{
		db: db,
	}
}
