package main

import "fmt"


func main(){

	var mymap map[int]string

	if(mymap==nil){
		fmt.Println("this is map is nil")

	}

	mymap=make(map[int]string);
	if(mymap==nil){
		fmt.Println("this is map is nil after make")

	}

	fmt.Println(mymap[1]);

	mymap[10]="rohit"
	mymap[20]="rahul"
	fmt.Printf("This map after assiging value: %v",mymap)
	fmt.Printf("\nThis map after assiging value: %+v",mymap)
	fmt.Printf("\nThis map after assiging value: %#v\n",mymap)

	value,oky:=mymap[10]

	if oky {
    fmt.Println("Key exists:", value)
} else {
    fmt.Println("Key does not exist")
	
}
}