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
	fmt.Println("Хай, напиши что хочешь сделать варианты: 1) Зарегистрироваться 2) Войти ")
	fmt.Scanf("%d", &douser)
	if douser == 1 {
		newUser := registrstration()
		fmt.Println("Пользователь", newUser.NameUser, "успешно создан!")
	} else if douser == 2 {
		login()
	} else {
		fmt.Println("Ты неправильно ввел, попробуй еще раз")
	}

}
func registrstration() User {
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
		Root:     root,
	}
	users = append(users, Newuser)
	shell(Newuser)
	return Newuser
}
func login() {
	var login string
	var pasw string
	fmt.Println("Введи логин: ")
	fmt.Scanf("%s", &login)
	fmt.Println("Введи пароль: ")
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
			fmt.Println("Пароль или логин не верный!")
			os.Exit(0)
		}

	}

}
func shell(lu User) {
	fmt.Println("Вы успешно авторизовались!")
	for {
		var command string
		fmt.Printf(">>: ")
		fmt.Scanf("%s", &command)

		switch command {
		case "checkall":
			troot := rootcheck(lu)
			if troot != true {
				fmt.Println("У вас недостаточно прав!")
			} else {
				fmt.Println("Все юзеры:", users)
			}
		case "whoi":
			fmt.Println("Вы:", lu.NameUser)
		case "exit":
			os.Exit(0)
		default:
			fmt.Println("Неверная команда!")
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
