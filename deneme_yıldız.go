package reqbody

type DenemeBody struct {
	Univ_adi     []string `json:"univ_adi"`
	Bolum_adi    []string `json:"bolum_adi"`
	Sehir        []string `json:"sehir"`
	UcretMin     *int     `json:"ucret_min"`
	UcretMax     *int     `json:"ucret_max"`
	RankMin      *int     `json:"rank_min"`
	RankMax      *int     `json:"rank_max"`
	PuanMin      *int     `json:"puan_min"`
	PuanMax      *int     `json:"puan_max"`
	Limit        *int     `json:"limit"` //her sayfada kaç sonuç olacağı
	Page         *int     `json:"page"`  //şu an hangi sayfada
	SehirCikar   []string `json:"sehir_yok"`
	UnivCikar    []string `json:"univ_yok"`
	BolumCikar   []string `json:"bolum_yok"`
	Kurum        []string `json:"kurum"` //vakıf/devlet
	Alan         []string `json:"alan"`
	Kategori     *string  `json:"kategori"`
	Sirala       *string  `json:"sirala"`
	Fakulte      []string `json:"fakulte"`
	FakulteCikar []string `json:"fakulte_yok"`
	Yil          []string `json:"yil"`
}

/*
type DenemeBody struct {
	Name    string `json:"name`
	Surname string `json:"surname`
}
*/

//EKLENECEKLER
//fakülte
