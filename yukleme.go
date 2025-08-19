package tercihrobotu

import (
	"encoding/json"
	//"fmt"
	"os"
)

func LoadListe(filename string) ([]TercRo, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var tercihler []TercRo
	err = json.Unmarshal(data, &tercihler)
	if err != nil {
		return nil, err
	}

	return tercihler, nil
}

func SaveListe() ([]TercRo, error) {
	tercihler, err := LoadListe("liste.json")
	if err != nil {
		return nil, err
	}
	return tercihler, nil
}
