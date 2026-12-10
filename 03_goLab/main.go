package main

import "fmt"

func main(){

	fmt.Printf("%s", "Hello rohit");

	fmt.Printf("%s","Your Detail\n");

	var firstname string="rohit";
	var middlename="c";
	lastname:="yadav";

	fullname:=fmt.Sprintf("First name: %s \n Middle Name:%s \n Last name: %s",firstname,middlename,lastname);

	fmt.Print(fullname);
}