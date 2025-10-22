package main

import (
	"fmt"
	"sync"
	"time"
)

//package level variables:
	const totalTickets = 50
	var conferenceName= "Go Conference"
	var remainingTickets uint = 50
	var bookingList =make([]UserData, 0)

	type UserData struct {
		firstName string
		lastName string
		email string
		numberOfTickets uint
	}


	var wg = sync.WaitGroup{} 


func main() {

	//greet us
	greetUser()
	


		//get user input

		firstName, lastName, email, userBookedTicket:=getUserInput()

		//validate user input
		isValidEmail, isValidName, isValidUserTicket:=userValidate(firstName, lastName, email, userBookedTicket)

		if(!isValidName){
			fmt.Println("Your first name or Last Name is too short!")
		}

		if(!isValidEmail){
			fmt.Println("Your email doesn't have @ sign!")
		}
		
		if(!isValidUserTicket){
			fmt.Println("You intered Incorrect number of tickets")
		
		}

		 //book ticket

		if isValidName && isValidEmail && isValidUserTicket {

			remainingTickets, bookingList = bookTicket( firstName, lastName, email, userBookedTicket)

			if userBookedTicket < 50{
				fmt.Printf("%v tickets remain for %v \n", remainingTickets, conferenceName)
			}

			//get first names
			firstNames := getFirstNames()
			fmt.Printf("List of attendees: %v\n", firstNames)

			//send ticket  asynchronous thread
			wg.Add(1)
			go sendTicket( userBookedTicket, firstName, lastName, email)


			if remainingTickets == 0 {
				fmt.Println("Our conference is sold out! Come back next year.")
				// break
		}

		}else{
			fmt.Println("Please Try Again!")
		}

		wg.Wait()
}


func greetUser(){
	fmt.Printf("Welcome to our %v booking application!\n", conferenceName)
	fmt.Printf("We have %v tickets and %v are still available\n", totalTickets, remainingTickets)
	fmt.Println("Get your ticket here to attend")
}

func getFirstNames( ) []string{
	firstNames :=[]string{}

	for _, booking := range bookingList{
	
		firstNames =append(firstNames, booking.firstName) 
		}
		return firstNames
}


func getUserInput() (string, string, string, uint){
	var firstName string
	var lastName string
	var email string
	var userBookedTicket uint
		

	fmt.Println("Enter your first Name here:")
	fmt.Scanln(&firstName)
	fmt.Println("Enter your last Name here:")
	fmt.Scanln(&lastName)
	fmt.Println("Enter your email address here:")
	fmt.Scanln(&email)
	fmt.Println("Enter number of tickets:")
	fmt.Scanln(&userBookedTicket)

	return firstName, lastName, email, userBookedTicket
}


func bookTicket( firstName string, lastName string, email string, userBookedTicket uint,) (uint, []UserData) {
	remainingTickets = remainingTickets - userBookedTicket
	var userData= UserData{
		firstName: firstName,
		lastName: lastName,
		email: email,
		numberOfTickets: userBookedTicket,
	}

	bookingList= append(bookingList,  userData)

	fmt.Printf("Thank you %v %v for booking %v tickets you will receive the confirmation at email %v \n", firstName, lastName, userBookedTicket, email)

	return remainingTickets, bookingList
}


func sendTicket( userBookedTicket uint, firstName string, lastName string, email string){

	time.Sleep(10 * time.Second)

	ticket := fmt.Sprintf("%v tickets for %v %v", userBookedTicket, firstName, lastName)

	fmt.Println("####################")

	fmt.Printf("This ticket is for:\n First Name: %v \n Last Name:%v \n Tickets:%v \n Email address:%v\n",firstName, lastName, ticket, email)

	fmt.Println("####################")

	wg.Done()
}
