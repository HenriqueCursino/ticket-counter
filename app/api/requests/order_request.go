package requests

type Order struct {
	SessionId string `json:"sessionId" validate:"required"`
	Items     []Item `json:"tickets" validate:"min=1, required"`
	TTL       int64  `json:"expirationMinutes" validate:"min=0"`
}

type Item struct {
	LotId    string `json:"lotId" validate:"required"`
	Quantity int    `json:"quantity" validate:"min=1,required"`
}
