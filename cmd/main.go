package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
)

/* This is a simple command-line todo list. It does not use a database and simply mimics this behavior,
so it's for practice purposes only unless you want to have the program open all the time.
Users will run the program and be greeted with a menu for viewing their list, adding to it, or "completing" a task (deleting it).
For now, there are only a few tickets:
1. Create "Menu" view (COMPLETE)
2. Create Todo item structure (COMPLETE)
3. View function (COMPLETE)
4. Add function (COMPLETE)
5. Delete function (COMPLETE)
6. Main control flow (WIP)

Other ideas:
	Add a description to each item that can be viewed through a "view more" function
*/

//1. Create "Menu" View
/* Displays a simple text menu to the user, prompts user to pick an option. Returns that option. */
func viewMenu(scanner *bufio.Scanner) int{
	fmt.Println("=========================================== ")
	fmt.Println("Welcome to GoList! Choose an option below. ")
	fmt.Println("=========================================== ")
	fmt.Printf("\n 1. View List\n 2. Add Item\n 3. Complete Item\n 4. Exit\n\n")

	var option int
	var err error
	fmt.Println("Type a number to pick an option...")
	if scanner.Scan() {
		inputStr := scanner.Text()
		option, err = strconv.Atoi(inputStr)
		if err != nil {
			fmt.Println("invalid input. Enter an integer.")
			return 0
		}
	}
	if scanner.Err() != nil {
		fmt.Println("error reading input")
	}
	

	return option

}

//2. Create Todo item structure
/* simulated database structure for todo list items. Items have a Place (their ID and current place in order. 
	This will change as items are added and removed.), a Name (their display name), and a Description (which will remain empty for now).
	Our TODO list will be a simple slice of Item structs. */
type Item struct {
	Place int
	Name string
	Description string
}

// 4. Add function
// TODO: Add error handling
/* Returns a slice of Items with a new Item appended to it.
	Description is always empty */
func addItem(itemsList []Item, place int, name string) []Item{
	return append(itemsList, Item{Place: place, Name: name, Description: ""})
}

// 3. View function (viewItem).
/* Takes an Item slice and displays each Item to the console */
func viewItems(itemsList []Item) {
	fmt.Println("========== GO LIST ==========\n")
	for _, v := range itemsList {
		fmt.Printf("%v: %v\n", v.Place, v.Name)
	}
	fmt.Println("\n========== END ==============\n")
}

// 5. Delete function (delItem)
/* Removes an item from the slice, and changes the place value of each item accordingly (I.E. moving all items after a removal "up" one place)
	Takes the item list and an int denoting the place of the item to delete. Handles error wherein the item is not found. */
func delItem(itemsList []Item, place int) ([]Item, error) {

	if place < 1 || place > len(itemsList) {
		return itemsList, errors.New("error: Item not found")
	}

	itemsFirstHalf := itemsList[:place-1]
	itemsSecondHalf := itemsList[place:]
	
	//Adjust item numbers
	for i := range itemsSecondHalf {
		itemsSecondHalf[i].Place--
	}
	
	//Remove item from list. This is done by copying the numbers before the target and the numbers after the target into a new slice.
	newItems := append(itemsFirstHalf, itemsSecondHalf...)
	return newItems, nil


}

func main() {
	var err error 
	var option int
	scanner := bufio.NewScanner(os.Stdin)

	itemsList :=[]Item{}
	itemsList = addItem(itemsList, 1, "First thing")
	itemsList = addItem(itemsList, 2, "Second thing")
	itemsList = addItem(itemsList, 3, "Third thing")
	
	// Menu: 1. View, 2. Add, 3. Delete, 4. Exit  
	Loop: for {option = viewMenu(scanner)
	switch option {
	case 1:
		viewItems(itemsList)
	case 2: //addItem(itemsList []Item, place int, name string) 
		fmt.Print("New Task Name: ")
		var itemName string
		scanner.Scan()
		itemName = scanner.Text()
		itemsList = addItem(itemsList, len(itemsList)+1, itemName)
		//TODO: Add error handling
	case 3: //delItem(itemsList []Item, place int) ([]Item, error)
		fmt.Print("Choose a number to complete: ")
		var itemNumber int
		fmt.Scan(&itemNumber)
		itemsList, err = delItem(itemsList, itemNumber)
		if err != nil {
			fmt.Println(err)
		}
	case 4:
		fmt.Println("Goodbye!")
		break Loop
	default: 
		fmt.Println("option not found.")}
	}

	


	
}