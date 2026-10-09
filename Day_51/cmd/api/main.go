package main

import (
	"fmt"
	"errors"
	// "log"
	// "net/http"
	// "strconv"
)
// func Handler(w http.ResponseWriter, r *http.request){
// 	w.Write([]byte("Welcome to this go go go"))
// }


// type Area interface{
// 	Area() float32
// }
// type square struct{
// 	side float32
// }
// type trianggle struct{
// 	base, height float32
// }
// func (s square) Area () float32{
// 	return s.side * s.side
// }
// func (t trianggle) Area() float32{
// 	return t.base * (0.5*t.height)
// }
// func printArea(a Area){
// 	fmt.Println("Area = ", a.Area())
// }

type Account struct{
	owner string
	balance float64
}

func NewAccount(owner string, initalBalance float64) *Account{
	return &Account{owner:owner,balance :initalBalance}
}

func (a *Account) Deposite (amount float64){
	a.balance += amount
}
func (a *Account) Wtihdraw (amount float64) error {
	if a.balance < amount{
		return errors.New("OOOOps, you have no sufficent balance in your account.")
	}
	a.balance -= amount
	return nil
}
func (a Account) Summary() {
	fmt.Printf("Dear customer %s your current balance is %.2f \n", a.owner, a.balance)
}



func main(){
	acc := NewAccount("sara", 1000)
	acc.Deposite(200)
	acc.Summary()
	acc.Wtihdraw(200)
	acc.Summary()
	acc.Wtihdraw(2000)
	
	


	// square := square{
	// 	side: 4.0,
	// }
	// triangle := trianggle{
	// 	base: 10.0,
	// 	height: 4.0,
	// }
	// printArea(square)
	// printArea(triangle)
	// var resturant bool = true
	// var area = "Mexico"
	// var price int
	// cashier := "Alemnew"
	// order, day := 12, "monday"
	// var(
	// 	city = "Addis"
	// 	menus = 20
	// )
	// fmt.Println("Hello World!!")
	// fmt.Println(resturant)
	// fmt.Println(area)
	// fmt.Println(price)
	// fmt.Println(cashier)
	// fmt.Println(order)
	// fmt.Println(day)
	// fmt.Println(city)
	// fmt.Println(menus)
	// type id  int
	// const (
	// 	_admin id = iota
	// 	finance
	// 	HR
	// 	intern
	// )
	// fmt.Println(admin)
	// fmt.Println(finance)
	// fmt.Println(HR)
	// fmt.Println(intern)

	// dish := "123"
	// fmt.Println(len(dish))
	// fmt.Println(([]rune(dish)))
	// num, _ := strconv.Atoi(dish)
	// fmt.Println(num)
	// text := strconv.Itoa(42)
	// fmt.Println(text)
	// input := "100"
	// if qty,err := strconv.Atoi(input); err == nil && qty > 0{
	// 	fmt.Println(qty)
	// }
	// menu := []string{"dorowort", "misr", "shiro"}
	// fmt.Println(len(menu))
	// for i,value := range menu{
	// 	fmt.Printf("%s : %d \n", value, i)
	// }
	// menu := map[string]int{
	// 	"pizza": 450,
	// 	"cake": 200,
	// 	"candy": 120}
	// for food, price := range menu {
	// 	fmt.Printf("for %s the price is %d \n",food, price)
	// }
	// if price,yes := menu["frice"]; !yes{
	// 	fmt.Println("can't find it")
	// }else{
	// 	fmt.Println(price)
	// }

	
// 	// enrollment("dd", "ss","mm","jj")

// 	fmt.Println("1")
// 	defer fmt.Println("2")
// 	fmt.Println("3")
// 	fmt.Println("4")
// }
// func enrollment(uni string, names ... string){
// 		for _,name := range names{
// 			fmt.Println(name)
// 		}
	}