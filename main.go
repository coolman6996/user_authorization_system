package main

import "fmt"

type User struct {
	NameUser string
	Password string
	Root bool
	Rating int //100/100
}
//slicequaauser := []int{}
func main(){
	root := User{
		Password : "12345", // Dont't ever to that
		NameUser : "admin",
		Root : true,
		Rating : 100,		
	}
	fmt.Println(root)
	newUser := registrstration()
	fmt.Println(newUser.NameUser)	
}
func registrstration() User{
	var pswd string //For attributs Password
	var name string
	var root bool
	var rate int // For attributs rating
	fmt.Println("Введите имя: ")
	fmt.Scan("%s", &name)
	fmt.Println("Введите пароль: ")
	fmt.Scan("%s", &pswd)
	fmt.Println("Он будет с правами рута: ")
	fmt.Scan("%t", &root)
	fmt.Println("Введите рейтинг: ")
	fmt.Scan("%d", &rate)
	Newuser := User{
		Password: pswd,
		NameUser: name,
		Root: root,
		Rating: rate,
	}
	return Newuser
}
//func (u User) lensliceuser(){
//	fmt.Println("All users is: ", len(slicequaauser))
//}
