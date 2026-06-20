import { AddToCartButton } from "@/features/cart/components/add-to-cart-button";
import type { StoreDetail } from "@/features/store/types";

type StoreDetailProps = {
  store: StoreDetail;
};

export function StoreDetail({ store }: StoreDetailProps) {
  return (
    <div style={{ display: "grid", gap: "28px" }}>
      <section
        className="hero-panel"
        style={{
          minHeight: "320px",
          boxShadow: "var(--shadow-card)",
        }}
      >
        <div
          className="hero-panel__image"
          style={{
            backgroundImage: store.image_url
              ? `url(${store.image_url})`
              : "linear-gradient(135deg, #d8d8d2, #efefe8)",
          }}
        />
        <div className="hero-panel__content">
          <div style={{ display: "flex", gap: "10px", flexWrap: "wrap" }}>
            <span
              className="page-kicker"
              style={{
                background: "rgba(255,255,255,0.14)",
                borderColor: "rgba(255,255,255,0.14)",
                color: "#ffffff",
              }}
            >
              {store.category?.name ?? "Category"}
            </span>
            <span
              className={`status-chip ${store.is_open ? "status-chip--open" : "status-chip--closed"}`}
            >
              {store.is_open ? "営業中" : "準備中"}
            </span>
          </div>
          <h1 style={{ margin: 0, fontSize: "44px", lineHeight: 1.02 }}>
            {store.name}
          </h1>
          <p style={{ margin: 0, maxWidth: "620px", color: "rgba(255,255,255,0.84)", lineHeight: 1.7 }}>
            {store.description}
          </p>
          <div style={{ display: "flex", flexWrap: "wrap", gap: "10px" }}>
            <span className="page-kicker" style={heroMetaStyle}>
              配達料 {store.delivery_fee}円
            </span>
            <span className="page-kicker" style={heroMetaStyle}>
              最低注文金額 {store.minimum_order_amount}円
            </span>
            <span className="page-kicker" style={heroMetaStyle}>
              {store.address}
            </span>
          </div>
        </div>
      </section>

      <section style={{ display: "grid", gap: "18px" }}>
        <div className="page-header" style={{ marginBottom: 0 }}>
          <span className="page-kicker">Menu</span>
          <h2 style={{ margin: 0, fontSize: "34px", lineHeight: 1.05 }}>おすすめメニュー</h2>
          <p className="page-subtitle">
            Uber Eats っぽい流れで、気になるメニューをその場でカートに追加できます。
          </p>
        </div>

        <div style={{ display: "grid", gap: "16px" }}>
          {store.menu_items.map((item) => (
            <article
              key={item.id}
              style={{
                display: "grid",
                gridTemplateColumns: "minmax(0, 1fr) 280px",
                gap: "20px",
                background: "var(--surface)",
                border: "1px solid rgba(17,17,17,0.06)",
                borderRadius: "8px",
                padding: "20px",
                boxShadow: "var(--shadow-soft)",
              }}
            >
              <div>
                <div
                  style={{
                    display: "flex",
                    alignItems: "center",
                    gap: "10px",
                    flexWrap: "wrap",
                    marginBottom: "8px",
                  }}
                >
                  <h3 style={{ margin: 0, fontSize: "18px" }}>{item.name}</h3>
                  <span className={`status-chip ${item.is_available ? "status-chip--open" : "status-chip--closed"}`}>
                    {item.is_available ? "販売中" : "販売停止中"}
                  </span>
                </div>
                <p style={{ margin: "0 0 12px", color: "var(--muted)", lineHeight: 1.6 }}>
                  {item.description}
                </p>
                <div style={{ fontSize: "22px", fontWeight: 800 }}>{item.price}円</div>
              </div>
              <div
                style={{
                  display: "grid",
                  alignContent: "space-between",
                  gap: "12px",
                }}
              >
                <div
                  style={{
                    borderRadius: "8px",
                    border: "1px solid rgba(17,17,17,0.06)",
                    backgroundImage: item.image_url
                      ? `url(${item.image_url})`
                      : "linear-gradient(135deg, #ecebe4, #f8f7f2)",
                    backgroundSize: "cover",
                    backgroundPosition: "center",
                    minHeight: "160px",
                  }}
                />
                <AddToCartButton
                  menuItemId={item.id}
                  isAvailable={item.is_available && store.is_open}
                />
              </div>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}

const heroMetaStyle = {
  background: "rgba(255,255,255,0.14)",
  borderColor: "rgba(255,255,255,0.14)",
  color: "#ffffff",
} as const;
