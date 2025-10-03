package main

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

var users []User

type User struct {
	NameUser string
	Password string
	Root     bool
}

func main() {
	var rootpswd string
	fmt.Println("Enter root password:")
	fmt.Scanf("%s", &rootpswd)
	hashedA, err := bcrypt.GenerateFromPassword([]byte(rootpswd), 8)
	if err != nil {
		log.Fatal(err)
	}
	hashedRP := string(hashedA)
	defer func() {
		fmt.Println(users)
	}()
	root := User{
		Password: hashedRP,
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
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(pswd), 8)
	if err != nil {
		log.Fatal(err)
	}
	hashedPassword := string(hashedBytes)
	Newuser := User{
		Password: hashedPassword,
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
	fmt.Println("Enter your login: ")
	fmt.Scanf("%s", &login)
	fmt.Println("Enter your password: ")
	fmt.Scanf("%s", &pasw)
	found := false
	for _, user := range users {
		if user.NameUser == login {
			found = true
			err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(pasw))
			if err == nil {
				shell(user)
				return
			} else {
				fmt.Println("Password is incorrect!")
				os.Exit(0)
			}
		}
	}

	if !found {
		fmt.Println("User not found!")
		os.Exit(0)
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
		case "help":
			fmt.Println("whoi - write your name")
			fmt.Println("exit - exit to programm")
			fmt.Println("checkall - if you is root, will write all users")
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
