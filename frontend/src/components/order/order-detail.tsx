import type { OrderDetail as OrderDetailType } from "@/features/order/types";

type OrderDetailProps = {
  order: OrderDetailType;
};

export function OrderDetail({ order }: OrderDetailProps) {
  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "minmax(0, 1fr) 360px",
        gap: "24px",
        alignItems: "start",
      }}
    >
      <section
        style={{
          background: "var(--surface)",
          border: "1px solid rgba(17,17,17,0.06)",
          borderRadius: "8px",
          padding: "24px",
          boxShadow: "var(--shadow-soft)",
        }}
      >
        <span className="page-kicker">Order detail</span>
        <h1 style={{ margin: "14px 0 8px", fontSize: "36px" }}>注文詳細</h1>
        <div style={{ display: "grid", gap: "8px", color: "var(--muted)" }}>
          <div>注文ID: {order.id}</div>
          <div>ステータス: {order.status}</div>
          <div>配達先: {order.delivery_address}</div>
          <div>注文日時: {new Date(order.ordered_at).toLocaleString("ja-JP")}</div>
          <div>店舗: {order.store?.name ?? "-"}</div>
        </div>
      </section>

      <section
        style={{
          background: "var(--surface)",
          border: "1px solid rgba(17,17,17,0.06)",
          borderRadius: "8px",
          padding: "24px",
          boxShadow: "var(--shadow-soft)",
        }}
      >
        <h2 style={{ margin: "0 0 16px", fontSize: "24px" }}>商品</h2>
        <div style={{ display: "grid", gap: "12px" }}>
          {order.order_items.map((item) => (
            <div
              key={item.id}
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                gap: "16px",
                paddingBottom: "12px",
                borderBottom: "1px solid var(--border)",
              }}
            >
              <div>
                {item.menu_item_name} x {item.quantity}
              </div>
              <div>{item.price_at_ordered * item.quantity}円</div>
            </div>
          ))}
        </div>
      </section>

      <section
        className="summary-sticky"
        style={{
          background: "var(--surface)",
          border: "1px solid rgba(17,17,17,0.06)",
          borderRadius: "8px",
          padding: "24px",
          boxShadow: "var(--shadow-soft)",
        }}
      >
        <div style={{ display: "grid", gap: "12px" }}>
          <div style={rowStyle}>
            <span>小計</span>
            <span>{order.subtotal}円</span>
          </div>
          <div style={rowStyle}>
            <span>配達料</span>
            <span>{order.delivery_fee}円</span>
          </div>
          <div
            style={{
              ...rowStyle,
              paddingTop: "12px",
              borderTop: "1px solid var(--border)",
              fontWeight: 700,
            }}
          >
            <span>合計</span>
            <span>{order.total_amount}円</span>
          </div>
        </div>
      </section>
    </div>
  );
}

const rowStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
} as const;
