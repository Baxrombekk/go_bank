package main

import "fmt"

<<<<<<< HEAD
func main() {
	balans := 0

	for {
		var cmd int
		fmt.Println("Buyruq kiriting:")
		fmt.Println("1 - Balans ochish")
		fmt.Println("2 - Balansga qo‘shish")
		fmt.Println("3 - Balansdan yechish")
		fmt.Println("0 - Dasturdan chiqish")
		fmt.Scan(&cmd)

		if cmd == 0 {
			fmt.Println("Dastur tugadi")
			break
		}

		switch cmd {
		case 1:
			open_balance(&balans)
		case 2:
			add_balance(&balans)
		case 3:
			withdraw_balance(&balans)
		default:
			fmt.Println("Noto‘g‘ri buyruq")
		}

		fmt.Println("Hozirgi balans:", balans)
	}
}

func open_balance(balance *int) {
	fmt.Println("Yangi balansni kiriting:")
	fmt.Scan(balance)
	fmt.Println("Balans yangilandi!")
}

func add_balance(balance *int) {
	var amount int
	fmt.Println("Qancha qo‘shmoqchisiz?")
	fmt.Scan(&amount)

	*balance += amount
	fmt.Println(amount, "so‘m qo‘shildi!")
}

func withdraw_balance(balance *int) {
	var amount int
	fmt.Println("Qancha yechmoqchisiz?")
	fmt.Scan(&amount)

	if amount > *balance {
		fmt.Println("Xatolik: Balans yetarli emas!")
		return
	}

	*balance -= amount
	fmt.Println(amount, "so‘m yechildi!")
=======
//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click

// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	massiv := []int{2, 1, 1, 15, 4, 8, 7, 6, 5}
	for i := 0; i < len(massiv)-1; i++ {
		for j := 0; j < len(massiv)-1-i; j++ {
			if massiv[j] > massiv[j+1] {
				massiv[j], massiv[j+1] = massiv[j+1], massiv[j]
			}
		}
	}

	fmt.Println(massiv)

>>>>>>> 12a17ed26d151e987d6e2f6a32a6d72ef5090f36
}
