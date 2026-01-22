package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ciscogarcia/check-reminder/model"
)

func GetPayer(w http.ResponseWriter, r *http.Request) {
	payer := model.Payer{
		FirstName: "Patti",
		LastName:  "Diehl",
	}

	json.NewEncoder(w).Encode(payer)
}

func PostPayer(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	payer := model.Payer{}
	json.NewDecoder(r.Body).Decode(&payer)
	fmt.Println(payer)
}
