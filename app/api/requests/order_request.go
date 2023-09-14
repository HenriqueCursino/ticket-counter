package requests

type Order struct {
	SessionId string `json:"sessionId"`
	Items     []Item `json:"tickets"`
}

type Item struct {
	LotId    string `json:"lotId"`
	Quantity int    `json:"quantity"`
}
