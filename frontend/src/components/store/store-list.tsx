import Link from "next/link";
import type { StoreListItem } from "@/features/store/types";

type StoreListProps = {
  stores: StoreListItem[];
};

export function StoreList({ stores }: StoreListProps) {
  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "repeat(auto-fit, minmax(300px, 1fr))",
        gap: "20px",
      }}
    >
      {stores.map((store) => (
        <Link
          key={store.id}
          href={`/stores/${store.id}`}
          style={{
            display: "block",
            background: "var(--surface)",
            border: "1px solid rgba(17,17,17,0.06)",
            borderRadius: "8px",
            overflow: "hidden",
            textDecoration: "none",
            boxShadow: "var(--shadow-card)",
          }}
        >
          <div
            style={{
              height: "220px",
              backgroundImage: store.image_url
                ? `linear-gradient(rgba(17,17,17,0.06), rgba(17,17,17,0.34)), url(${store.image_url})`
                : "linear-gradient(135deg, #d8d8d2, #f1f1ec)",
              backgroundSize: "cover",
              backgroundPosition: "center",
            }}
          />
          <div style={{ padding: "20px" }}>
            <div
              style={{
                alignItems: "center",
                display: "flex",
                gap: "8px",
                flexWrap: "wrap",
                marginBottom: "12px",
              }}
            >
              <span className="page-kicker" style={{ padding: "6px 10px", fontSize: "12px" }}>
                {store.category?.name ?? "Category"}
              </span>
              <span className={`status-chip ${store.is_open ? "status-chip--open" : "status-chip--closed"}`}>
                {store.is_open ? "営業中" : "準備中"}
              </span>
            </div>
            <h2 style={{ margin: "0 0 10px", fontSize: "24px", lineHeight: 1.15 }}>
              {store.name}
            </h2>
            <p
              style={{
                margin: "0 0 14px",
                color: "var(--muted)",
                lineHeight: 1.6,
                minHeight: "52px",
              }}
            >
              {store.description}
            </p>
            <div
              style={{
                display: "flex",
                flexWrap: "wrap",
                gap: "10px",
              }}
            >
              <div className="page-kicker" style={{ padding: "7px 10px" }}>
                配達料 {store.delivery_fee}円
              </div>
              <div className="page-kicker" style={{ padding: "7px 10px" }}>
                最低 {store.minimum_order_amount}円
              </div>
            </div>
            <div style={{ marginTop: "14px", fontSize: "14px", color: "var(--muted)" }}>
              {store.address}
            </div>
          </div>
        </Link>
      ))}
    </div>
  );
}
