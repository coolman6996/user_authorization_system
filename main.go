package main

import "fmt"

type User struct {
	NameUser string
	Password string
	Root bool
}
//slicequaauser := []int{}
func main(){
	defer func () {
		fmt.Println("Спасибо за то что использовали нас!")
	}()
	root := User{
		Password : "12345", // Dont't ever to that
		NameUser : "admin",
		Root : true,		
	}
	fmt.Println(root)
	newUser := registrstration()
	fmt.Println(newUser.NameUser)	
}
func registrstration() User{
	var pswd string //For attributs Password
	var name string
	var root bool
	fmt.Println("Введите имя: ")
	fmt.Scanf("%s", &name)
	fmt.Println("Введите пароль: ")
	fmt.Scanf("%s", &pswd)
	fmt.Println("Он будет с правами рута: ")
	fmt.Scanf("%t", &root)
	Newuser := User{
		Password: pswd,
		NameUser: name,
		Root: root,
	}
	return Newuser
}
//func (u User) lensliceuser(){
//	fmt.Println("All users is: ", len(slicequaauser))
//}
