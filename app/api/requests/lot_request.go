package requests

type LoadLot struct {
	Id        string `json:"id" validate:"required"`
	Quantity  int64  `json:"quantity" validate:"min=0,required"`
	Sold      int64  `json:"sold" validate:"min=0"`
	Reserved  int64  `json:"reserved"`
	SectionId string `json:"sectionId" validate:"required"`
	EventId   string `json:"eventId" validate:"required"`
	TicketId  string `json:"TicketId" validate:"required"`
	Number    int64  `json:"number" validate:"required"`
}

type IncreaseLot struct {
	Id       string `json:"id" validate:"required"`
	Quantity int64  `json:"quantity" validate:"min=1, required"`
}

type Lot struct {
	Id        string `json:"id"`
	Available int    `json:"available"`
	Reserved  int    `json:"reserved"`
	Sold      int    `json:"sold"`
	Open      bool   `json:"open"`
}
