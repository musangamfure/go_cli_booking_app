package main

import "strings"


func userValidate( firstName string, lastName string, email string, userBookedTicket uint, ) (bool, bool, bool){
	
		isValidName:= len(firstName) > 2 && len(lastName) > 2
		isValidEmail:= strings.Contains(email, "@")
		isValidUserTicket:= userBookedTicket > 0 && userBookedTicket <= remainingTickets

		return isValidName, isValidEmail, isValidUserTicket
}