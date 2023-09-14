package requests

type LoadLot struct {
	Id       string `json:"id" validate:"required"`
	Quantity int64  `json:"quantity" validate:"required"`
}

type Lot struct {
	Id        string `json:"id"`
	Available int    `json:"available"`
	Reserved  int    `json:"reserved"`
	Sold      int    `json:"sold"`
	Open      bool   `json:"open"`
}
