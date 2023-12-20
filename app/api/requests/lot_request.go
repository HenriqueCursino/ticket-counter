package requests

type LoadLotRequest struct {
	Id        string `json:"id" validate:"required"`
	Quantity  int64  `json:"available" validate:"min=0,required"`
	Sold      int64  `json:"sold" validate:"min=0"`
	Reserved  int64  `json:"reserved" validate:"min=0"`
	SectionId string `json:"sectionId" validate:"required"`
	EventId   string `json:"eventId" validate:"required"`
	TicketId  string `json:"ticketId" validate:"required"`
	Number    int64  `json:"number" validate:"min=0,required"`
	Open      bool   `json:"open"`
	TTL       int64  `json:"expirationMinutes" validate:"min=0,required"`
}

type IncreaseLot struct {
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
