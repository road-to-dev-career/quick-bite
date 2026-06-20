import type { AddCartItemRequest, AddCartItemResponse } from "@/features/cart/types";
import { fetchJson } from "@/lib/fetcher";

export async function addCartItem(
  input: AddCartItemRequest,
): Promise<AddCartItemResponse> {
  return fetchJson<AddCartItemResponse>("/api/cart/items", {
    method: "POST",
    credentials: "include",
    body: JSON.stringify(input),
  });
}
