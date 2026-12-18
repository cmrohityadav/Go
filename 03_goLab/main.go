package main

import "fmt"


func main(){

	s:=new([]int);
	fmt.Println(s);
	fmt.Println(*s);

	var m_slice []int=[]int{10,20,30};
	m_slice[1]=100;
	fmt.Println(m_slice);
}