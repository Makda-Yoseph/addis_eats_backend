package main

import (
	"encoding/json"
	"errors"
	"net/http"

	// "strconv"
	"html/template"

	"github.com/Makda-Yoseph/addis_eats_backend.git/internal/menu"
)


func (app *application) health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`{"status":"available"}`))

}

type orderInput struct {
	ID     string   `json:"id"`
	Area   string   `json:"area"`
	IsPaid bool     `json:"is_paid"`
	Items  []string `json:"items"` 
}




	



func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	dishes, err := app.store.AllDishes()
	if err != nil {
		app.logger.Println(err)
	writeError(w, http.StatusInternalServerError, "could not load dishes")
		return
	}



	json.NewEncoder(w).Encode(dishes)
}


func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.store.GetbyId(id)
	if err != nil {
		if errors.Is(err, ErrDishNotFound) {
		
		 
			w.Write([]byte(`{"error":"dish not found"}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}


	json.NewEncoder(w).Encode(dish)
}

func (app *application) createDish(w http.ResponseWriter, r *http.Request) {
	
	var dish menu.Dish
	err := json.NewDecoder(r.Body).Decode(&dish)
	if err != nil {
		
		w.WriteHeader(http.StatusBadRequest) 
		w.Write([]byte(`{"error":"invalid JSON format"}`))
		return
	}


	if dish.Name == "" || dish.PriceSantim <= 0 {
		w.WriteHeader(http.StatusUnprocessableEntity) 
		w.Write([]byte(`{"error":"name is required and price must be positive"}`))
		return
	}

	
	app.store.AddDish(dish)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dish)
}

