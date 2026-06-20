export type OwnerStore = {
  id: string;
  owner_user_id: string;
  category_id: string;
  name: string;
  description: string;
  image_url: string;
  address: string;
  opening_time: string;
  closing_time: string;
  delivery_fee: number;
  minimum_order_amount: number;
  is_open: boolean;
};

export type OwnerStoreMenuItem = {
  id: string;
  name: string;
  description: string;
  price: number;
  image_url: string;
  is_available: boolean;
};

export type OwnerStoreMenusResponse = {
  menu_items: OwnerStoreMenuItem[];
};

export type UpdateOwnerStoreRequest = {
  category_id: string;
  name: string;
  description: string;
  image_url: string;
  address: string;
  opening_time: string;
  closing_time: string;
  delivery_fee: number;
  minimum_order_amount: number;
  is_open: boolean;
};

export type UpsertStoreMenuRequest = {
  name: string;
  description: string;
  image_url: string;
  price: number;
  is_available: boolean;
};

export type CreateMenuResponse = {
  menu_item: OwnerStoreMenuItem;
};
