"use client";

import type { CreateOrderRequest } from "@/features/order/types";
import { fetchNoContent } from "@/lib/fetcher";

export async function createOrder(input: CreateOrderRequest): Promise<void> {
  await fetchNoContent("/api/orders", {
    method: "POST",
    credentials: "include",
    body: JSON.stringify(input),
  });
}
