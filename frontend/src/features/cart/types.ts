export type AddCartItemRequest = {
  menu_item_id: string;
  quantity: number;
};

export type AddCartItemResponse = {
  message: string;
};

export type CartApiErrorResponse = {
  error?: string;
  message?: string;
};

export type CartItem = {
  id: string;
  menu_item_id: string;
  name: string;
  quantity: number;
  price_at_added: number;
  subtotal: number;
};

export type CartStore = {
  id: string;
  name: string;
  delivery_fee: number;
};

export type Cart = {
  id: string;
  store: CartStore;
  items: CartItem[];
  subtotal: number;
  delivery_fee: number;
  total_amount: number;
};

export type GetCartResponse = {
  cart: Cart;
};

export type UpdateCartItemRequest = {
  cartItemId: string;
  quantity: number;
};

export type DeleteCartItemRequest = {
  cartItemId: string;
};
