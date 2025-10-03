package main

import (
	"fmt"
	"os"
)

var users []User

type User struct {
	NameUser string
	Password string
	Root     bool
}

func main() {

	defer func() {
		fmt.Println(users)
	}()
	root := User{
		Password: "12345", // Dont't ever to that
		NameUser: "admin",
		Root:     true,
	}
	users = append(users, root)
	var douser int
	fmt.Println("Hi, write what you want to do: 1) Register 2) Login ")
	fmt.Scanf("%d", &douser)
	if douser == 1 {
		newUser := registrstration()
		fmt.Println("User", newUser.NameUser, "successfully created!")
	} else if douser == 2 {
		login()
	} else {
		fmt.Println("Your entered is incorrcted, try again!")
	}

}
func registrstration() User {
	var pswd string //For attributs Password
	var name string
	var root bool
	fmt.Println("Enter name: ")
	fmt.Scanf("%s", &name)
	fmt.Println("Enter password: ")
	fmt.Scanf("%s", &pswd)
	fmt.Println("It is root(true/false): ")
	fmt.Scanf("%t", &root)
	Newuser := User{
		Password: pswd,
		NameUser: name,
		Root:     root,
	}
	users = append(users, Newuser)
	shell(Newuser)
	return Newuser
}
func login() {
	var login string
	var pasw string
	fmt.Println("Enter youe login: ")
	fmt.Scanf("%s", &login)
	fmt.Println("Enter you password: ")
	fmt.Scanf("%s", &pasw)
	found := false
	for _, user := range users {
		if user.NameUser == login {
			found = true
		}
		if user.NameUser == login && user.Password == pasw {
			if found != false {
				shell(user)
			}
		} else {
			fmt.Println("Password or login is incorrected!")
			os.Exit(0)
		}

	}

}
func shell(lu User) {
	fmt.Println("You have successfully logged in.!")
	for {
		var command string
		fmt.Printf(">>: ")
		fmt.Scanf("%s", &command)

		switch command {
		case "checkall":
			troot := rootcheck(lu)
			if troot != true {
				fmt.Println("You don't have enough rights!")
			} else {
				fmt.Println("All users:", users)
			}
		case "whoi":
			fmt.Println("You are:", lu.NameUser)
		case "exit":
			os.Exit(0)
		default:
			fmt.Println("Incorrect command!")
		}

	}
}
func rootcheck(lu User) bool {
	if lu.Root != true {
		return false
	} else {
		return true
	}
}
