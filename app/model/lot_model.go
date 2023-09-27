package model

import (
	"encoding/json"
	"ticket-counter/app/api/requests"
)

type Lot struct {
	Id        string `json:"id" redis:"id"`
	Available int    `json:"available" redis:"available"`
	Reserved  int    `json:"reserved" redis:"reserved"`
	Sold      int    `json:"sold" redis:"sold"`
	Open      bool   `json:"open" redis:"open"`
	EventId   string `json:"eventId" redis:"eventId"`
	SectionId string `json:"sectionId" redis:"sectionId"`
	TicketId  string `json:"ticketId" redis:"ticketId"`
	Number    int    `json:"number" redis:"number"`
}

func FromLoadLotRequest(lotReq requests.LoadLotRequest) (*Lot, error) {
	marshal, err := json.Marshal(lotReq)
	if err != nil {
		return nil, err
	}
	var lot = new(Lot)
	errUnmarshal := json.Unmarshal(marshal, &lot)
	if errUnmarshal != nil {
		return nil, errUnmarshal
	}
	lot.Available = int(lotReq.Quantity)

	if lot.Number < 0 {
		lot.Number = 0
	}

	if lot.Sold < 0 {
		lot.Sold = 0
	}

	if lot.Reserved < 0 {
		lot.Reserved = 0
	}

	if lot.Available < 0 {
		lot.Available = 0
	}

	lot.Open = lotReq.Open

	return lot, nil

}
