package requests

type LoadLot struct {
	Id       string `json:"id"`
	Quantity int64  `json:"quantity"`
}

type Lot struct {
	Id        string `json:"id"`
	Available int    `json:"available"`
	Reserved  int    `json:"reserved"`
	Sold      int    `json:"sold"`
	Open      bool   `json:"open"`
}
