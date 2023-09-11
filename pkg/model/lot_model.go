package model

type Lot struct {
	Id        string `json:"id" redis:"id"`
	Available int    `json:"available" redis:"available"`
	Reserved  int    `json:"reserved" redis:"reserved"`
	Sold      int    `json:"sold" redis:"sold"`
	Open      bool   `json:"open" redis:"open"`
}
