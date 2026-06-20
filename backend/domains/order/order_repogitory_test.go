package order

import (
	"quick_bite/test"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestListByStoreID_(t *testing.T) {
	t.Run("storeIDにひもずく注文を取得できる", func(t *testing.T) {
		db := test.SetUpDB(t, &Order{})

		targetStoreID := uuid.New()
		otherStoreID := uuid.New()
		targetOrderID := uuid.New()

		os := []*Order{
			{
				ID:              targetOrderID,
				UserID:          uuid.New(),
				StoreID:         targetStoreID,
				Status:          OrderStatusReady,
				Subtotal:        100,
				DeliveryFee:     100,
				TotalAmount:     3000,
				DeliveryAddress: "DeliveryAddress",
				OrderedAt:       time.Now(),
			},
			{
				ID:              uuid.New(),
				UserID:          uuid.New(),
				StoreID:         otherStoreID,
				Status:          OrderStatusReady,
				Subtotal:        100,
				DeliveryFee:     100,
				TotalAmount:     3000,
				DeliveryAddress: "DeliveryAddress",
				OrderedAt:       time.Now(),
			},
		}

		oRepo := NewOrderRepogitory(db)

		for i := range os {
			if err := oRepo.Create(*os[i]); err != nil {
				t.Fatal(err)
			}
		}

		o, err := oRepo.GetByStoreAndOrderID(targetOrderID, targetStoreID)
		if err != nil {
			t.Fatal(err)
		}
		if o == nil {
			t.Fatal(err)
		}
	})

}
