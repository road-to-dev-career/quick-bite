export type CreateOrderRequest = {
  delivery_address: string;
};

export type OrderListItem = {
  id: string;
  user_id: string;
  store_id: string;
  status: string;
  subtotal: number;
  delivery_fee: number;
  total_amount: number;
  delivery_address: string;
  ordered_at: string;
  accepted_at?: string | null;
  preparing_at?: string | null;
  ready_at?: string | null;
  canceled_at?: string | null;
};

export type OrderItem = {
  id: string;
  order_id: string;
  menu_item_id: string;
  menu_item_name: string;
  quantity: number;
  price_at_ordered: number;
};

export type OrderUser = {
  id: string;
  name: string;
  email: string;
  role: string;
};

export type OrderStore = {
  id: string;
  name: string;
  description: string;
  image_url: string;
  address: string;
  delivery_fee: number;
  minimum_order_amount: number;
  is_open: boolean;
};

export type OrderDetail = {
  id: string;
  user_id: string;
  user?: OrderUser;
  store_id: string;
  store?: OrderStore;
  status: string;
  subtotal: number;
  delivery_fee: number;
  total_amount: number;
  delivery_address: string;
  order_items: OrderItem[];
  ordered_at: string;
  accepted_at?: string | null;
  preparing_at?: string | null;
  ready_at?: string | null;
  canceled_at?: string | null;
};
