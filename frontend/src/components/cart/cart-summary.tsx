import Link from "next/link";
import type { Cart } from "@/features/cart/types";

type CartSummaryProps = {
  cart: Cart;
};

export function CartSummary({ cart }: CartSummaryProps) {
  return (
    <div style={{ display: "grid", gap: "24px" }}>
      <section
        style={{
          background: "var(--surface)",
          border: "1px solid var(--border)",
          borderRadius: "8px",
          padding: "24px",
        }}
      >
        <div style={{ marginBottom: "16px" }}>
          <h1 style={{ margin: "0 0 8px", fontSize: "32px" }}>カート</h1>
          <p style={{ margin: 0, color: "var(--muted)", lineHeight: 1.6 }}>
            {cart.store.name} の商品を注文します。
          </p>
        </div>

        <div style={{ display: "grid", gap: "16px" }}>
          {cart.items.map((item) => (
            <article
              key={item.id}
              style={{
                display: "grid",
                gridTemplateColumns: "minmax(0, 1fr) auto",
                gap: "16px",
                alignItems: "center",
                paddingBottom: "16px",
                borderBottom: "1px solid var(--border)",
              }}
            >
              <div>
                <h2 style={{ margin: "0 0 6px", fontSize: "18px" }}>
                  {item.name}
                </h2>
                <div style={{ color: "var(--muted)", fontSize: "14px" }}>
                  数量: {item.quantity} / 単価: {item.price_at_added}円
                </div>
              </div>
              <div style={{ fontWeight: 700 }}>{item.subtotal}円</div>
            </article>
          ))}
        </div>
      </section>

      <section
        style={{
          background: "var(--surface)",
          border: "1px solid var(--border)",
          borderRadius: "8px",
          padding: "24px",
          maxWidth: "420px",
          justifySelf: "end",
          width: "100%",
        }}
      >
        <div
          style={{
            display: "grid",
            gap: "12px",
            fontSize: "15px",
          }}
        >
          <div style={rowStyle}>
            <span>小計</span>
            <span>{cart.subtotal}円</span>
          </div>
          <div style={rowStyle}>
            <span>配達料</span>
            <span>{cart.delivery_fee}円</span>
          </div>
          <div
            style={{
              ...rowStyle,
              paddingTop: "12px",
              borderTop: "1px solid var(--border)",
              fontWeight: 700,
              fontSize: "18px",
            }}
          >
            <span>合計</span>
            <span>{cart.total_amount}円</span>
          </div>
        </div>

        <div style={{ marginTop: "20px", display: "grid", gap: "12px" }}>
          <Link
            href="/stores"
            style={{
              display: "grid",
              placeItems: "center",
              height: "44px",
              borderRadius: "8px",
              border: "1px solid var(--border)",
              fontWeight: 700,
            }}
          >
            買い物を続ける
          </Link>
          <button
            type="button"
            disabled
            style={{
              height: "44px",
              border: "none",
              borderRadius: "8px",
              background: "var(--surface-muted)",
              color: "var(--muted)",
              fontWeight: 700,
            }}
          >
            次で注文確認へ進めます
          </button>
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
