package main

import (
	"fmt"
	"log"

	tercihrobotu "gitlab.com/mgh-bilisim-dev/tercih-robotu"
)

func main() {
	data, err := tercihrobotu.LoadListe("liste.json")
	if err != nil {
		log.Fatal(err)
	}

	filters := []tercihrobotu.Filtreler{

		tercihrobotu.NumberFilter{
			Min: 0,
			Max: 10000,
			NF:  func(t tercihrobotu.TercRo) int { return t.Rank },
		},
		tercihrobotu.NumberFilter{
			Min: 0,
			Max: 50,
			NF:  func(t tercihrobotu.TercRo) int { return t.Ucret },
		},
		tercihrobotu.StringFilter{
			Name: "Ankara",
			SF:   func(t tercihrobotu.TercRo) string { return t.Sehir },
		},
		tercihrobotu.StringFilter{
			Name: "ODTÜ",
			SF:   func(t tercihrobotu.TercRo) string { return t.Univ_adi },
		},
	}

	result := tercihrobotu.Filter(filters, data)

	println("kkily")

	for _, t := range result {
		fmt.Printf("%s - %s - %s - %d - %d\n", t.Univ_adi, t.Bolum_adi, t.Sehir, t.Rank, t.Puan)
	}
}
