package main

import (
	// "errors"
	"log"
	"net/http"
	"os"
	// "fmt"
	// "github.com/Makda-Yoseph/addis_eats_backend.git/internal/delivery"
	// "github.com/Makda-Yoseph/addis_eats_backend.git/internal/menu"
	// "github.com/Makda-Yoseph/addis_eats_backend.git/internal/order"
)
type application struct {
	logger *log.Logger
	store  *memoryStore
}


func main(){

	

	app := &application{
		logger: log.New(os.Stdout, "", log.Ldate|log.Ltime),
		store:  NewMemoryStore(),
	}

	
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", app.health)
	mux.HandleFunc("GET /menu", app.listDishes)
	mux.HandleFunc("GET /menu/{id}", app.showDish)
	mux.HandleFunc("POST /menu", app.createDish)

	
	app.logger.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

	// order1 := order.Order{Area: "Bole"}
	// order1.AddItem(menu.Dish{Name: "DoroWot", PriceSantim: 200020})
	// order1.AddItem(menu.Dish{Name: "pasta", PriceSantim: 30050})

	// order2 := order.Order{Area: "Bole"}

	// order3 := order.Order{Area: "Ayat"}
	// order3.AddItem(menu.Dish{Name: "DoroWot", PriceSantim: 200020})
	// order3.AddItem(menu.Dish{Name: "pasta", PriceSantim: 30050})

	// PrintOrderResult("order-1", order1)
	// PrintOrderResult("order-2", order2)
	// PrintOrderResult("order-3", order3)



}

// func PrintOrderResult( label string, o order.Order ) {
// 	total, err := o.Total()
// 	if err != nil{
// 		if errors.Is(err, order.ErrEmptyOrder){
// 			fmt.Printf("%s -> Rejected: your order is empty, please add a dish.\n", label)
// 			return
// 		}
// 		if errors.Is(err, delivery.ErrUnservedArea){
// 			fmt.Printf("%s -> Rejected: we do not deliver to %q yet.\n", label, o.Area)
// 			return
// 		}
// 		fmt.Printf("%s -> Unexpected error: %v\n", label, err)
// 		return
// 	}
// 	fmt.Printf("%s -> Success! Total to pay: %d Santim\n", label, total)
// }