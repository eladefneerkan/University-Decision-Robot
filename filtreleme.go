package tercihrobotu

import "strings"

type Filtreler interface {
	filtrele(arr []TercRo) []TercRo
}

func Filter(filters []Filtreler, arr []TercRo) []TercRo {
	filtered := arr
	for _, f := range filters {
		filtered = f.filtrele(filtered)
	}
	return filtered
}

///////////////////////////////////////////////////////////////////////////////////////////////

type MultiContainsStringFilter struct {
	Substrings []string
	SF         func(TercRo) string
}

func (f MultiContainsStringFilter) filtrele(input []TercRo) []TercRo {
	var result []TercRo
	for _, item := range input {
		field := strings.ToLower(f.SF(item))
		for _, substr := range f.Substrings {
			if strings.Contains(field, strings.ToLower(substr)) {
				result = append(result, item)
				break
			}
		}
	}
	return result
}

///////////////////////////////////////////////////////////////////////////////////////////////

type MultiNotStringFilter struct {
	Exclude []string
	SF      func(TercRo) string
}

func (f MultiNotStringFilter) filtrele(input []TercRo) []TercRo {
	var result []TercRo
	for _, item := range input {
		value := strings.ToLower(f.SF(item))
		exclude := false
		for _, ex := range f.Exclude {
			if value == strings.ToLower(ex) {
				exclude = true
				break
			}
		}
		if !exclude {
			result = append(result, item)
		}
	}
	return result
}

///////////////////////////////////////////////////////////////////////////////////////////////

/*
type StringFilter struct {
	Name string
	SF   func(t TercRo) string //SF = string filtresi
}

func (s StringFilter) filtrele(arr []TercRo) []TercRo {
	var temp_arr []TercRo
	for _, t := range arr {
		if s.SF(t) == s.Name {
			temp_arr = append(temp_arr, t)
		}
	}
	return temp_arr
}
*/
///////////////////////////////////////////////////////////////////////////////////////////////

type NumberFilter struct {
	Min int
	Max int
	NF  func(t TercRo) int //NF = number filtresi
}

func (n NumberFilter) filtrele(arr []TercRo) []TercRo {
	var temp_arr []TercRo
	for _, t := range arr {
		val := n.NF(t)
		if val >= n.Min && val <= n.Max {
			temp_arr = append(temp_arr, t)
		}
	}
	return temp_arr
}

/*
type SingleNumber struct {
	Number int
	SNF    func(t TercRo) int
}

func (k SingleNumber) filtrele(arr []TercRo) []TercRo {
	var temp_arr []TercRo
	for _, t := range arr {
		if k.SNF(t) == k.Number {
			temp_arr = append(temp_arr, t)
		}
	}
	return temp_arr
}*/

///////////////////////////////////////////////////////////////////////////////////////////////
//alt yapılar

type Rank struct {
	Min int
	Max int
}

type Sehir struct {
	Name string
}

type Universte struct {
	Name string
}

type Ucret struct {
	Min int
	Max int
}

type Bolum struct {
	Name string
}

type Puan struct {
	Min int
	Max int
}

type Kurum struct {
	Name string
}

type Alan struct {
	Name string
}

type Fakulte struct {
	Name string
}

type Yil struct {
	Name string
}
