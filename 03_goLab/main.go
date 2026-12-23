package main

import "fmt"


func main(){
	var m_slice []int
	fmt.Println(m_slice)
	m_slice=append(m_slice,250)
	m_slice=append(m_slice,350)
	fmt.Println(m_slice);
}