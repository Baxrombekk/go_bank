package main

import "fmt"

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
}
