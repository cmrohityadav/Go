package main

import "fmt"


type order uint8;

	const (
		MARKET order=iota
		Limit 
		Sl
		FOK
		IOC
	)

func main(){

	fmt.Printf("%s", "Hello rohit");

	fmt.Printf("%s","Your Detail\n");

	var firstname string="rohit";
	var middlename="c";
	lastname:="yadav";

	fullname:=fmt.Sprintf("First name: %s \n Middle Name:%s \n Last name: %s",firstname,middlename,lastname);

	fmt.Print(fullname);

	var todayorder order=FOK;
	fmt.Println();
	fmt.Print(todayorder)

fmt.Println();
	fmt.Print("rohit","rahul");
	fmt.Println()

	fmt.Println("Order ID:", 101)
	fmt.Println("Status:", "NEW")

fmt.Printf("user:%srollno:%d","rohit",66);
	


	
}