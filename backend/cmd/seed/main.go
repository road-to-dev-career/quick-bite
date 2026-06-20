package main

import (
	"fmt"
	"quick_bite/db"
)

func main() {
	if err := db.Seed(); err != nil {
		fmt.Println("Failed to seed database:", err)
		return
	}
}
