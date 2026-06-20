export type StoreCategory = {
  id: string;
  name: string;
  slug: string;
};

export type StoreListItem = {
  id: string;
  category: StoreCategory;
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

export type StoreListResponse = {
  stores: StoreListItem[];
};

export type StoreDetailMenuItem = {
  id: string;
  name: string;
  description: string;
  price: number;
  image_url: string;
  is_available: boolean;
};

export type StoreDetail = {
  id: string;
  category: StoreCategory;
  name: string;
  description: string;
  image_url: string;
  address: string;
  opening_time: string;
  closing_time: string;
  delivery_fee: number;
  minimum_order_amount: number;
  is_open: boolean;
  menu_items: StoreDetailMenuItem[];
};

export type StoreDetailResponse = {
  store: StoreDetail;
};
