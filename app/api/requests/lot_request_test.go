package requests_test

import (
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
	"ticket-counter/app/api/requests"
)

func TestLotRequest(t *testing.T) {

	var lot requests.LoadLot

	lot.Id = "1"
	lot.Quantity = 500

	j, err := json.Marshal(lot)
	assert.Nil(t, err)

	fmt.Println(string(j))

}
