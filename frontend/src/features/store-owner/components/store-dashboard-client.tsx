"use client";

import Link from "next/link";
import type { FormEvent, ReactNode } from "react";
import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { getClientErrorMessage } from "@/lib/fetcher";
import {
  createStoreMenu,
  deleteStoreMenu,
  updateOwnStore,
  updateStoreMenu,
} from "@/features/store-owner/api";
import type {
  OwnerStore,
  OwnerStoreMenuItem,
  UpsertStoreMenuRequest,
} from "@/features/store-owner/types";

type StoreDashboardClientProps = {
  initialStore: OwnerStore;
  initialMenus: OwnerStoreMenuItem[];
};

type MenuFormState = UpsertStoreMenuRequest;

const emptyMenuForm: MenuFormState = {
  name: "",
  description: "",
  image_url: "",
  price: 0,
  is_available: true,
};

export function StoreDashboardClient({
  initialStore,
  initialMenus,
}: StoreDashboardClientProps) {
  const router = useRouter();
  const [store, setStore] = useState(initialStore);
  const [menus, setMenus] = useState(initialMenus);
  const [storeMessage, setStoreMessage] = useState("");
  const [storeError, setStoreError] = useState(false);
  const [isSavingStore, setIsSavingStore] = useState(false);

  const [menuForm, setMenuForm] = useState<MenuFormState>(emptyMenuForm);
  const [editingMenuId, setEditingMenuId] = useState<string | null>(null);
  const [menuMessage, setMenuMessage] = useState("");
  const [menuError, setMenuError] = useState(false);
  const [pendingMenuId, setPendingMenuId] = useState<string | null>(null);
  const [isSavingMenu, setIsSavingMenu] = useState(false);

  const storeSummary = useMemo(
    () => [
      { label: "営業状態", value: store.is_open ? "営業中" : "休止中" },
      { label: "配達料", value: `${store.delivery_fee}円` },
      { label: "最低注文金額", value: `${store.minimum_order_amount}円` },
      { label: "メニュー数", value: `${menus.length}件` },
    ],
    [menus.length, store.delivery_fee, store.is_open, store.minimum_order_amount],
  );

  const handleStoreSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setIsSavingStore(true);
    setStoreMessage("");
    setStoreError(false);

    try {
      await updateOwnStore(store);
      setStoreMessage("店舗情報を更新しました");
      router.refresh();
    } catch (error) {
      setStoreError(true);
      setStoreMessage(getClientErrorMessage(error, "店舗情報の更新に失敗しました"));
    } finally {
      setIsSavingStore(false);
    }
  };

  const handleEditMenu = (menu: OwnerStoreMenuItem) => {
    setEditingMenuId(menu.id);
    setMenuForm({
      name: menu.name,
      description: menu.description,
      image_url: menu.image_url,
      price: menu.price,
      is_available: menu.is_available,
    });
    setMenuMessage("");
    setMenuError(false);
  };

  const handleCancelEdit = () => {
    setEditingMenuId(null);
    setMenuForm(emptyMenuForm);
    setMenuMessage("");
    setMenuError(false);
  };

  const handleMenuSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setIsSavingMenu(true);
    setMenuMessage("");
    setMenuError(false);

    try {
      if (editingMenuId) {
        await updateStoreMenu(editingMenuId, menuForm);
        setMenus((current) =>
          current.map((menu) =>
            menu.id === editingMenuId ? { ...menu, ...menuForm } : menu,
          ),
        );
        setMenuMessage("メニューを更新しました");
      } else {
        const response = await createStoreMenu(menuForm);
        setMenus((current) => [response.menu_item, ...current]);
        setMenuMessage("メニューを追加しました");
      }

      setEditingMenuId(null);
      setMenuForm(emptyMenuForm);
      router.refresh();
    } catch (error) {
      setMenuError(true);
      setMenuMessage(getClientErrorMessage(error, "メニューの保存に失敗しました"));
    } finally {
      setIsSavingMenu(false);
    }
  };

  const handleDeleteMenu = async (menuId: string) => {
    setPendingMenuId(menuId);
    setMenuMessage("");
    setMenuError(false);

    try {
      await deleteStoreMenu(menuId);
      setMenus((current) => current.filter((menu) => menu.id !== menuId));
      if (editingMenuId === menuId) {
        handleCancelEdit();
      }
      setMenuMessage("メニューを削除しました");
      router.refresh();
    } catch (error) {
      setMenuError(true);
      setMenuMessage(getClientErrorMessage(error, "メニュー削除に失敗しました"));
    } finally {
      setPendingMenuId(null);
    }
  };

  return (
    <div style={{ display: "grid", gap: "28px" }}>
      <section className="surface-card" style={{ padding: "24px" }}>
        <div className="page-header" style={{ marginBottom: "20px" }}>
          <span className="page-kicker">Store owner</span>
          <h1 className="page-title">自分の店舗</h1>
          <p className="page-subtitle">
            店舗情報の確認と編集、メニュー管理、注文一覧への導線をここにまとめています。
          </p>
        </div>

        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))",
            gap: "14px",
            marginBottom: "22px",
          }}
        >
          {storeSummary.map((item) => (
            <div
              key={item.label}
              style={{
                padding: "16px",
                borderRadius: "8px",
                border: "1px solid rgba(17,17,17,0.06)",
                background: "var(--surface-elevated)",
              }}
            >
              <div style={{ fontSize: "13px", color: "var(--muted)", marginBottom: "6px" }}>
                {item.label}
              </div>
              <div style={{ fontSize: "22px", fontWeight: 800 }}>{item.value}</div>
            </div>
          ))}
        </div>

        <div style={{ display: "flex", gap: "12px", flexWrap: "wrap" }}>
          <Link href="/store/orders" className="app-link">
            注文一覧を見る
          </Link>
        </div>
      </section>

      <section
        style={{
          display: "grid",
          gridTemplateColumns: "minmax(0, 1fr) minmax(0, 1fr)",
          gap: "24px",
          alignItems: "start",
        }}
      >
        <form className="surface-card" style={{ padding: "24px" }} onSubmit={handleStoreSubmit}>
          <div className="page-header" style={{ marginBottom: "18px" }}>
            <span className="page-kicker">Store profile</span>
            <h2 style={{ margin: 0, fontSize: "30px" }}>店舗情報を編集</h2>
            <p className="page-subtitle">
              店舗名、説明、配達条件、営業時間を更新できます。
            </p>
          </div>

          <div style={{ display: "grid", gap: "16px" }}>
            <LabeledInput label="店舗名">
              <input
                value={store.name}
                onChange={(event) =>
                  setStore((current) => ({ ...current, name: event.target.value }))
                }
                required
                style={inputStyle}
              />
            </LabeledInput>

            <LabeledInput label="説明">
              <textarea
                value={store.description}
                onChange={(event) =>
                  setStore((current) => ({
                    ...current,
                    description: event.target.value,
                  }))
                }
                rows={4}
                style={textareaStyle}
              />
            </LabeledInput>

            <LabeledInput label="画像URL">
              <input
                value={store.image_url}
                onChange={(event) =>
                  setStore((current) => ({
                    ...current,
                    image_url: event.target.value,
                  }))
                }
                style={inputStyle}
              />
            </LabeledInput>

            <LabeledInput label="住所">
              <input
                value={store.address}
                onChange={(event) =>
                  setStore((current) => ({
                    ...current,
                    address: event.target.value,
                  }))
                }
                required
                style={inputStyle}
              />
            </LabeledInput>

            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: "16px" }}>
              <LabeledInput label="営業開始">
                <input
                  type="time"
                  value={toTimeInputValue(store.opening_time)}
                  onChange={(event) =>
                    setStore((current) => ({
                      ...current,
                      opening_time: replaceTimePart(
                        current.opening_time,
                        event.target.value,
                      ),
                    }))
                  }
                  required
                  style={inputStyle}
                />
              </LabeledInput>
              <LabeledInput label="営業終了">
                <input
                  type="time"
                  value={toTimeInputValue(store.closing_time)}
                  onChange={(event) =>
                    setStore((current) => ({
                      ...current,
                      closing_time: replaceTimePart(
                        current.closing_time,
                        event.target.value,
                      ),
                    }))
                  }
                  required
                  style={inputStyle}
                />
              </LabeledInput>
            </div>

            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: "16px" }}>
              <LabeledInput label="配達料">
                <input
                  type="number"
                  min={0}
                  value={store.delivery_fee}
                  onChange={(event) =>
                    setStore((current) => ({
                      ...current,
                      delivery_fee: Number(event.target.value),
                    }))
                  }
                  style={inputStyle}
                />
              </LabeledInput>
              <LabeledInput label="最低注文金額">
                <input
                  type="number"
                  min={0}
                  value={store.minimum_order_amount}
                  onChange={(event) =>
                    setStore((current) => ({
                      ...current,
                      minimum_order_amount: Number(event.target.value),
                    }))
                  }
                  style={inputStyle}
                />
              </LabeledInput>
            </div>

            <label
              style={{
                display: "flex",
                alignItems: "center",
                gap: "10px",
                fontWeight: 600,
              }}
            >
              <input
                type="checkbox"
                checked={store.is_open}
                onChange={(event) =>
                  setStore((current) => ({
                    ...current,
                    is_open: event.target.checked,
                  }))
                }
              />
              営業中にする
            </label>

            {storeMessage ? (
              <p style={{ margin: 0, color: storeError ? "var(--danger)" : "var(--success)" }}>
                {storeMessage}
              </p>
            ) : null}

            <button type="submit" disabled={isSavingStore} style={primaryButtonStyle}>
              {isSavingStore ? "保存中..." : "店舗情報を保存"}
            </button>
          </div>
        </form>

        <section className="surface-card" style={{ padding: "24px" }}>
          <div className="page-header" style={{ marginBottom: "18px" }}>
            <span className="page-kicker">Menu manager</span>
            <h2 style={{ margin: 0, fontSize: "30px" }}>
              {editingMenuId ? "メニューを編集" : "メニューを追加"}
            </h2>
            <p className="page-subtitle">
              販売状態を含めて、メニューの追加・更新・削除ができます。
            </p>
          </div>

          <form onSubmit={handleMenuSubmit} style={{ display: "grid", gap: "16px" }}>
            <LabeledInput label="メニュー名">
              <input
                value={menuForm.name}
                onChange={(event) =>
                  setMenuForm((current) => ({ ...current, name: event.target.value }))
                }
                required
                style={inputStyle}
              />
            </LabeledInput>

            <LabeledInput label="説明">
              <textarea
                value={menuForm.description}
                onChange={(event) =>
                  setMenuForm((current) => ({
                    ...current,
                    description: event.target.value,
                  }))
                }
                rows={4}
                style={textareaStyle}
              />
            </LabeledInput>

            <LabeledInput label="画像URL">
              <input
                value={menuForm.image_url}
                onChange={(event) =>
                  setMenuForm((current) => ({
                    ...current,
                    image_url: event.target.value,
                  }))
                }
                style={inputStyle}
              />
            </LabeledInput>

            <div style={{ display: "grid", gridTemplateColumns: "1fr auto", gap: "16px" }}>
              <LabeledInput label="価格">
                <input
                  type="number"
                  min={0}
                  value={menuForm.price}
                  onChange={(event) =>
                    setMenuForm((current) => ({
                      ...current,
                      price: Number(event.target.value),
                    }))
                  }
                  style={inputStyle}
                />
              </LabeledInput>

              <label
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: "10px",
                  fontWeight: 600,
                  paddingTop: "30px",
                }}
              >
                <input
                  type="checkbox"
                  checked={menuForm.is_available}
                  onChange={(event) =>
                    setMenuForm((current) => ({
                      ...current,
                      is_available: event.target.checked,
                    }))
                  }
                />
                販売中
              </label>
            </div>

            {menuMessage ? (
              <p style={{ margin: 0, color: menuError ? "var(--danger)" : "var(--success)" }}>
                {menuMessage}
              </p>
            ) : null}

            <div style={{ display: "flex", gap: "12px", flexWrap: "wrap" }}>
              <button type="submit" disabled={isSavingMenu} style={primaryButtonStyle}>
                {isSavingMenu
                  ? "保存中..."
                  : editingMenuId
                    ? "メニューを更新"
                    : "メニューを追加"}
              </button>
              {editingMenuId ? (
                <button type="button" onClick={handleCancelEdit} style={secondaryButtonStyle}>
                  編集をキャンセル
                </button>
              ) : null}
            </div>
          </form>
        </section>
      </section>

      <section className="surface-card" style={{ padding: "24px" }}>
        <div className="page-header" style={{ marginBottom: "18px" }}>
          <span className="page-kicker">Current menus</span>
          <h2 style={{ margin: 0, fontSize: "30px" }}>登録済みメニュー</h2>
          <p className="page-subtitle">
            ここから編集や削除ができます。商品の販売状態も確認できます。
          </p>
        </div>

        {menus.length === 0 ? (
          <div className="empty-state">まだメニューがありません。</div>
        ) : (
          <div style={{ display: "grid", gap: "16px" }}>
            {menus.map((menu) => {
              const isPending = pendingMenuId === menu.id;
              return (
                <article
                  key={menu.id}
                  style={{
                    display: "grid",
                    gridTemplateColumns: "140px minmax(0, 1fr) auto",
                    gap: "18px",
                    padding: "18px",
                    border: "1px solid rgba(17,17,17,0.06)",
                    borderRadius: "8px",
                    background: "var(--surface-elevated)",
                  }}
                >
                  <div
                    style={{
                      minHeight: "100px",
                      borderRadius: "8px",
                      backgroundImage: menu.image_url
                        ? `url(${menu.image_url})`
                        : "linear-gradient(135deg, #ecebe4, #f8f7f2)",
                      backgroundSize: "cover",
                      backgroundPosition: "center",
                    }}
                  />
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
                      <h3 style={{ margin: 0, fontSize: "20px" }}>{menu.name}</h3>
                      <span
                        className={`status-chip ${
                          menu.is_available ? "status-chip--open" : "status-chip--closed"
                        }`}
                      >
                        {menu.is_available ? "販売中" : "販売停止中"}
                      </span>
                    </div>
                    <p style={{ margin: "0 0 10px", color: "var(--muted)", lineHeight: 1.6 }}>
                      {menu.description || "説明はまだありません。"}
                    </p>
                    <div style={{ fontWeight: 800, fontSize: "20px" }}>{menu.price}円</div>
                  </div>
                  <div style={{ display: "grid", gap: "10px", alignContent: "start" }}>
                    <button
                      type="button"
                      onClick={() => handleEditMenu(menu)}
                      style={secondaryButtonStyle}
                    >
                      編集
                    </button>
                    <button
                      type="button"
                      disabled={isPending}
                      onClick={() => handleDeleteMenu(menu.id)}
                      style={{
                        ...secondaryButtonStyle,
                        color: "var(--danger)",
                      }}
                    >
                      {isPending ? "削除中..." : "削除"}
                    </button>
                  </div>
                </article>
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}

function LabeledInput({
  label,
  children,
}: {
  label: string;
  children: ReactNode;
}) {
  return (
    <label style={{ display: "grid", gap: "8px" }}>
      <span style={{ fontSize: "14px", fontWeight: 700 }}>{label}</span>
      {children}
    </label>
  );
}

function toTimeInputValue(value: string): string {
  const date = new Date(value);
  const hours = String(date.getUTCHours()).padStart(2, "0");
  const minutes = String(date.getUTCMinutes()).padStart(2, "0");
  return `${hours}:${minutes}`;
}

function replaceTimePart(originalISO: string, timeValue: string): string {
  const [hours, minutes] = timeValue.split(":");
  const date = new Date(originalISO);
  date.setUTCHours(Number(hours), Number(minutes), 0, 0);
  return date.toISOString();
}

const inputStyle = {
  width: "100%",
  height: "48px",
  borderRadius: "14px",
  border: "1px solid var(--border)",
  padding: "0 14px",
  background: "var(--surface-elevated)",
} as const;

const textareaStyle = {
  width: "100%",
  borderRadius: "14px",
  border: "1px solid var(--border)",
  padding: "12px 14px",
  background: "var(--surface-elevated)",
  resize: "vertical",
  font: "inherit",
} as const;

const primaryButtonStyle = {
  height: "46px",
  padding: "0 18px",
  borderRadius: "999px",
  border: "none",
  background: "var(--primary)",
  color: "#ffffff",
  fontWeight: 700,
} as const;

const secondaryButtonStyle = {
  height: "40px",
  padding: "0 14px",
  borderRadius: "999px",
  border: "1px solid var(--border)",
  background: "var(--surface)",
  color: "var(--foreground)",
  fontWeight: 700,
} as const;
