package usecase

import (
	"testing"

	"quick_bite/apperror"
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/order"
	"quick_bite/domains/orderitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/mock"
)

type MockCreateOrderCartRepository struct {
	mock.Mock
}

func (m *MockCreateOrderCartRepository) GetByUserID(userID uuid.UUID) (*cart.Cart, error) {
	args := m.Called(userID)

	var c *cart.Cart
	if v := args.Get(0); v != nil {
		c = v.(*cart.Cart)
	}

	return c, args.Error(1)
}

func (m *MockCreateOrderCartRepository) Delete(c cart.Cart) error {
	args := m.Called(c)
	return args.Error(0)
}

type MockCreateOrderCartItemRepository struct {
	mock.Mock
}

func (m *MockCreateOrderCartItemRepository) List(cartID uuid.UUID) ([]*cartitem.CartItem, error) {
	args := m.Called(cartID)

	var items []*cartitem.CartItem
	if v := args.Get(0); v != nil {
		items = v.([]*cartitem.CartItem)
	}

	return items, args.Error(1)
}

func (m *MockCreateOrderCartItemRepository) DeleteMany(items []*cartitem.CartItem) error {
	args := m.Called(items)
	return args.Error(0)
}

type MockCreateOrderStoreRepository struct {
	mock.Mock
}

func (m *MockCreateOrderStoreRepository) Get(id uuid.UUID) (*store.Store, error) {
	args := m.Called(id)

	var s *store.Store
	if v := args.Get(0); v != nil {
		s = v.(*store.Store)
	}

	return s, args.Error(1)
}

type MockCreateOrderMenuItemRepository struct {
	mock.Mock
}

func (m *MockCreateOrderMenuItemRepository) Get(id uuid.UUID) (*menuitem.MenuItem, error) {
	args := m.Called(id)

	var item *menuitem.MenuItem
	if v := args.Get(0); v != nil {
		item = v.(*menuitem.MenuItem)
	}

	return item, args.Error(1)
}

type MockCreateOrderOrderRepository struct {
	mock.Mock
}

func (m *MockCreateOrderOrderRepository) Create(o order.Order) error {
	args := m.Called(o)
	return args.Error(0)
}

type MockCreateOrderOrderItemRepository struct {
	mock.Mock
}

func (m *MockCreateOrderOrderItemRepository) CreateMany(items []*orderitem.OrderItem) error {
	args := m.Called(items)
	return args.Error(0)
}

type MockCreateOrderTxManager struct {
	mock.Mock
	repos *CreateOrderTxRepositories
}

func (m *MockCreateOrderTxManager) Transaction(fn func(repos *CreateOrderTxRepositories) error) error {
	args := m.Called()
	if args.Error(0) != nil {
		return args.Error(0)
	}

	return fn(m.repos)
}

func TestCreateOrderUsecase_Execute_returnsStoreClosedWhenStoreIsClosed(t *testing.T) {
	userID := uuid.New()
	cartID := uuid.New()
	storeID := uuid.New()

	cartRepo := new(MockCreateOrderCartRepository)
	cartItemRepo := new(MockCreateOrderCartItemRepository)
	menuItemRepo := new(MockCreateOrderMenuItemRepository)
	storeRepo := new(MockCreateOrderStoreRepository)
	txManager := new(MockCreateOrderTxManager)

	c := &cart.Cart{
		ID:      cartID,
		UserID:  userID,
		StoreID: storeID,
	}
	items := []*cartitem.CartItem{
		{
			ID:         uuid.New(),
			CartID:     cartID,
			MenuItemID: uuid.New(),
			Quantity:   1,
		},
	}

	cartRepo.On("GetByUserID", userID).Return(c, nil)
	cartItemRepo.On("List", cartID).Return(items, nil)
	storeRepo.On("Get", storeID).Return(&store.Store{
		ID:                 storeID,
		IsOpen:             false,
		MinimumOrderAmount: 1000,
	}, nil)

	uc := NewCreateOrderUsecaseWithDeps(
		cartRepo,
		cartItemRepo,
		menuItemRepo,
		storeRepo,
		txManager,
		nil,
	)

	err := uc.Execute(userID, CreateOrderRequest{DeliveryAddress: "Tokyo"})
	if err != apperror.ErrStoreIsNotOpen {
		t.Fatalf("expected ErrStoreIsNotOpen, got %v", err)
	}

	cartRepo.AssertExpectations(t)
	cartItemRepo.AssertExpectations(t)
	storeRepo.AssertExpectations(t)
	txManager.AssertNotCalled(t, "Transaction")
}

func TestCreateOrderUsecase_Execute_createsOrderAndClearsCart(t *testing.T) {
	userID := uuid.New()
	cartID := uuid.New()
	storeID := uuid.New()
	menuItemID1 := uuid.New()
	menuItemID2 := uuid.New()

	cartRepo := new(MockCreateOrderCartRepository)
	cartItemRepo := new(MockCreateOrderCartItemRepository)
	menuItemRepo := new(MockCreateOrderMenuItemRepository)
	storeRepo := new(MockCreateOrderStoreRepository)
	txCartRepo := new(MockCreateOrderCartRepository)
	txCartItemRepo := new(MockCreateOrderCartItemRepository)
	txMenuItemRepo := new(MockCreateOrderMenuItemRepository)
	txOrderRepo := new(MockCreateOrderOrderRepository)
	txOrderItemRepo := new(MockCreateOrderOrderItemRepository)
	txManager := &MockCreateOrderTxManager{
		repos: &CreateOrderTxRepositories{
			OrderRepo:     txOrderRepo,
			MenuItemRepo:  txMenuItemRepo,
			OrderItemRepo: txOrderItemRepo,
			CartItemRepo:  txCartItemRepo,
			CartRepo:      txCartRepo,
		},
	}

	c := &cart.Cart{
		ID:      cartID,
		UserID:  userID,
		StoreID: storeID,
	}
	items := []*cartitem.CartItem{
		{
			ID:           uuid.New(),
			CartID:       cartID,
			MenuItemID:   menuItemID1,
			Quantity:     2,
			PriceAtAdded: 800,
		},
		{
			ID:           uuid.New(),
			CartID:       cartID,
			MenuItemID:   menuItemID2,
			Quantity:     1,
			PriceAtAdded: 600,
		},
	}
	storeEntity := &store.Store{
		ID:                 storeID,
		IsOpen:             true,
		DeliveryFee:        300,
		MinimumOrderAmount: 1000,
	}
	menuItem1 := &menuitem.MenuItem{
		ID:          menuItemID1,
		StoreID:     storeID,
		Name:        "Burger",
		IsAvailable: true,
	}
	menuItem2 := &menuitem.MenuItem{
		ID:          menuItemID2,
		StoreID:     storeID,
		Name:        "Fries",
		IsAvailable: true,
	}

	cartRepo.On("GetByUserID", userID).Return(c, nil)
	cartItemRepo.On("List", cartID).Return(items, nil)
	storeRepo.On("Get", storeID).Return(storeEntity, nil)
	menuItemRepo.On("Get", menuItemID1).Return(menuItem1, nil)
	menuItemRepo.On("Get", menuItemID2).Return(menuItem2, nil)

	txManager.On("Transaction").Return(nil)
	txOrderRepo.
		On("Create", mock.MatchedBy(func(o order.Order) bool {
			return o.UserID == userID &&
				o.StoreID == storeID &&
				o.Status == order.OrderStatusPending &&
				o.DeliveryAddress == "Tokyo" &&
				o.Subtotal == 2200 &&
				o.DeliveryFee == 300 &&
				o.TotalAmount == 2500
		})).
		Return(nil)
	txMenuItemRepo.On("Get", menuItemID1).Return(menuItem1, nil)
	txMenuItemRepo.On("Get", menuItemID2).Return(menuItem2, nil)
	txOrderItemRepo.
		On("CreateMany", mock.MatchedBy(func(items []*orderitem.OrderItem) bool {
			if len(items) != 2 {
				return false
			}

			return items[0].MenuItemID == menuItemID1 &&
				items[0].MenuItemName == "Burger" &&
				items[0].Quantity == 2 &&
				items[0].PriceAtOrdered == 800 &&
				items[1].MenuItemID == menuItemID2 &&
				items[1].MenuItemName == "Fries" &&
				items[1].Quantity == 1 &&
				items[1].PriceAtOrdered == 600
		})).
		Return(nil)
	txCartItemRepo.On("DeleteMany", items).Return(nil)
	txCartRepo.On("Delete", *c).Return(nil)

	logger := zerolog.Nop()
	uc := NewCreateOrderUsecaseWithDeps(
		cartRepo,
		cartItemRepo,
		menuItemRepo,
		storeRepo,
		txManager,
		&logger,
	)

	err := uc.Execute(userID, CreateOrderRequest{DeliveryAddress: "Tokyo"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	cartRepo.AssertExpectations(t)
	cartItemRepo.AssertExpectations(t)
	storeRepo.AssertExpectations(t)
	menuItemRepo.AssertExpectations(t)
	txManager.AssertExpectations(t)
	txOrderRepo.AssertExpectations(t)
	txMenuItemRepo.AssertExpectations(t)
	txOrderItemRepo.AssertExpectations(t)
	txCartItemRepo.AssertExpectations(t)
	txCartRepo.AssertExpectations(t)
}
