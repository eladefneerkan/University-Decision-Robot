package tercihrobotu

type TercRo struct {
	Univ_adi  string `json:"univ_adi"`
	Bolum_adi string `json:"bolum_adi"`
	Sehir     string `json:"sehir"`
	Ucret     int    `json:"ucret"`
	Rank      int    `json:"rank"`
	Puan      int    `json:"puan"`
	Kurum     string `json:"kurum"`
	Alan      string `json:"alan"`
	Fakulte   string `json:"fakulte"`
	Yil       string `json:"yil"`
}
