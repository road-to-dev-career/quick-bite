package db

import (
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"
	"quick_bite/domains/categories"
	"quick_bite/domains/delivery"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/order"
	"quick_bite/domains/orderitem"
	"quick_bite/domains/store"
	"quick_bite/domains/users"
)

func Migrate() error {
	err := SetupDB()
	if err != nil {
		return err
	}

	d := GetDB()

	if err := d.AutoMigrate(
		&categories.Category{},
		&users.User{},
		&store.Store{},
		&menuitem.MenuItem{},
		&cart.Cart{},
		&cartitem.CartItem{},
		&order.Order{},
		&orderitem.OrderItem{},
		&delivery.Delivery{},
	); err != nil {
		return err
	}

	return nil
}
