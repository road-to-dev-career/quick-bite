"use client";

import { fetchNoContent } from "@/lib/fetcher";

async function runCourierAction(path: string): Promise<void> {
  await fetchNoContent(path, {
    method: "PATCH",
  });
}

export function assignCourierOrder(orderId: string): Promise<void> {
  return runCourierAction(`/api/courier/orders/${orderId}/assign`);
}

export function deliverCourierOrder(orderId: string): Promise<void> {
  return runCourierAction(`/api/courier/orders/${orderId}/deliver`);
}
