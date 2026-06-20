"use client";

import { fetchNoContent } from "@/lib/fetcher";

export async function updateStoreOrderStatus(
  orderId: string,
  status: string,
): Promise<void> {
  await fetchNoContent(`/api/store/orders/${orderId}/status`, {
    method: "PATCH",
    body: JSON.stringify({ status }),
  });
}
