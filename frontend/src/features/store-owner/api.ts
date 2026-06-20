"use client";

import { fetchJson, fetchNoContent } from "@/lib/fetcher";
import type {
  CreateMenuResponse,
  UpdateOwnerStoreRequest,
  UpsertStoreMenuRequest,
} from "@/features/store-owner/types";

export async function updateStoreOrderStatus(
  orderId: string,
  status: string,
): Promise<void> {
  await fetchNoContent(`/api/store/orders/${orderId}/status`, {
    method: "PATCH",
    body: JSON.stringify({ status }),
  });
}

export async function updateOwnStore(
  input: UpdateOwnerStoreRequest,
): Promise<void> {
  await fetchNoContent("/api/store", {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function createStoreMenu(
  input: UpsertStoreMenuRequest,
): Promise<CreateMenuResponse> {
  return fetchJson<CreateMenuResponse>("/api/store/menus", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function updateStoreMenu(
  menuId: string,
  input: UpsertStoreMenuRequest,
): Promise<void> {
  await fetchNoContent(`/api/store/menus/${menuId}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function deleteStoreMenu(menuId: string): Promise<void> {
  await fetchNoContent(`/api/store/menus/${menuId}`, {
    method: "DELETE",
  });
}
