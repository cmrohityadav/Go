package main

import "fmt"


func main(){

	order_id:=10001;
	side:="BUY"
	price:=50110
	qty:=2;

	actual_price:=(float64(price)/100)

	msg:=fmt.Sprintf("Order Id: %d side: %s Price: %.2f, Quantity: %d",order_id,side,actual_price,qty)

	fmt.Println("Server Msg::",msg)
	


	
}