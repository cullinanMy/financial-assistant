package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_2789026428")
		if err != nil {
			return err
		}

		// update field
		if err := collection.Fields.AddMarshaledJSONAt(4, []byte(`{
			"hidden": false,
			"id": "select1767278655",
			"maxSelect": 1,
			"name": "currency",
			"presentable": false,
			"required": false,
			"system": false,
			"type": "select",
			"values": [
				"UZS",
				"USD"
			]
		}`)); err != nil {
			return err
		}

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_2789026428")
		if err != nil {
			return err
		}

		// update field
		if err := collection.Fields.AddMarshaledJSONAt(4, []byte(`{
			"hidden": false,
			"id": "select1767278655",
			"maxSelect": 1,
			"name": "currency",
			"presentable": false,
			"required": false,
			"system": false,
			"type": "select",
			"values": [
				"ru",
				"UZS"
			]
		}`)); err != nil {
			return err
		}

		return app.Save(collection)
	})
}
