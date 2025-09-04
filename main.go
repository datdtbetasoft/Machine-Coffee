package main

import "fmt"

type CoffeeMachine struct {
	water, milk, beans, cups, money int
}

func (cm *CoffeeMachine) PrintState() {
	fmt.Println("The coffee machine has:")
	fmt.Printf("%d ml of water\n", cm.water)
	fmt.Printf("%d ml of milk\n", cm.milk)
	fmt.Printf("%d g of coffee beans\n", cm.beans)
	fmt.Printf("%d disposable cups\n", cm.cups)
	fmt.Printf("$%d of money\n", cm.money)
}

func (cm *CoffeeMachine) CanMake(water, milk, beans, cups int) (bool, string) {
	if cm.water < water {
		return false, "water"
	}
	if cm.milk < milk {
		return false, "milk"
	}
	if cm.beans < beans {
		return false, "coffee beans"
	}
	if cm.cups < cups {
		return false, "disposable cups"
	}
	return true, ""
}

func (cm *CoffeeMachine) Buy() {
	fmt.Println("What do you want to buy? 1 - espresso, 2 - latte, 3 - cappuccino, back - to main menu:")
	var choice string
	fmt.Scan(&choice)
	if choice == "back" {
		return
	}

	var w, m, b, cost int
	switch choice {
	case "1":
		w, m, b, cost = 250, 0, 16, 4
	case "2":
		w, m, b, cost = 350, 75, 20, 7
	case "3":
		w, m, b, cost = 200, 100, 12, 6
	default:
		return
	}

	ok, lacking := cm.CanMake(w, m, b, 1)
	if !ok {
		fmt.Printf("Sorry, not enough %s!\n", lacking)
	} else {
		fmt.Println("I have enough resources, making you a coffee!")
		cm.water -= w
		cm.milk -= m
		cm.beans -= b
		cm.cups--
		cm.money += cost
	}
}

func (cm *CoffeeMachine) Fill() {
	var w, m, b, c int
	fmt.Println("Write how many ml of water you want to add:")
	fmt.Scan(&w)
	fmt.Println("Write how many ml of milk you want to add:")
	fmt.Scan(&m)
	fmt.Println("Write how many grams of coffee beans you want to add:")
	fmt.Scan(&b)
	fmt.Println("Write how many disposable cups you want to add:")
	fmt.Scan(&c)
	cm.water += w
	cm.milk += m
	cm.beans += b
	cm.cups += c
}

func (cm *CoffeeMachine) Take() {
	fmt.Printf("I gave you $%d\n", cm.money)
	cm.money = 0
}

func main() {
	cm := CoffeeMachine{water: 400, milk: 540, beans: 120, cups: 9, money: 550}

	for {
		fmt.Println("Write action (buy, fill, take, remaining, exit):")
		var action string
		fmt.Scan(&action)
		switch action {
		case "buy":
			cm.Buy()
		case "fill":
			cm.Fill()
		case "take":
			cm.Take()
		case "remaining":
			cm.PrintState()
		case "exit":
			return
		}
	}
}
