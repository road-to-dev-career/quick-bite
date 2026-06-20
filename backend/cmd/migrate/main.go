package main

import "quick_bite/db"

func main() {

	err := db.Migrate()
	if err != nil {
		panic(err)
	}

}
