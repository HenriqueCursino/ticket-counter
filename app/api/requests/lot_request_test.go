package requests_test

import (
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
	"ticket-counter/app/api/requests"
)

func TestLotRequest(t *testing.T) {

	var lot requests.LoadLotRequest

	lot.Id = "1"
	lot.Quantity = 500
	lot.SectionId = "100"
	lot.Number = 1
	lot.Reserved = 10
	lot.Sold = 12
	lot.EventId = "ev1"
	lot.TicketId = "tkt1"

	j, err := json.Marshal(lot)
	assert.Nil(t, err)

	fmt.Println(string(j))

}
