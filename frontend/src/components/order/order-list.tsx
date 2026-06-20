import Link from "next/link";
import type { OrderListItem } from "@/features/order/types";

type OrderListProps = {
  orders: OrderListItem[];
  basePath?: string;
};

export function OrderList({ orders, basePath = "/orders" }: OrderListProps) {
  return (
    <div style={{ display: "grid", gap: "16px" }}>
      {orders.map((order) => (
        <Link
          key={order.id}
          href={`${basePath}/${order.id}`}
          style={{
            display: "grid",
            gap: "10px",
            background: "var(--surface)",
            border: "1px solid rgba(17,17,17,0.06)",
            borderRadius: "8px",
            padding: "20px",
            boxShadow: "var(--shadow-soft)",
          }}
        >
          <div
            style={{
              display: "flex",
              alignItems: "center",
              justifyContent: "space-between",
              gap: "16px",
              flexWrap: "wrap",
            }}
          >
            <strong style={{ fontSize: "18px" }}>注文ID: {order.id}</strong>
            <span className="status-chip status-chip--neutral">
              {order.status}
            </span>
          </div>
          <div style={{ color: "var(--muted)", fontSize: "14px" }}>
            配達先: {order.delivery_address}
          </div>
          <div style={{ color: "var(--muted)", fontSize: "14px" }}>
            注文日時: {new Date(order.ordered_at).toLocaleString("ja-JP")}
          </div>
          <div style={{ fontWeight: 800, fontSize: "18px" }}>合計: {order.total_amount}円</div>
        </Link>
      ))}
    </div>
  );
}
