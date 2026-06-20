import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { OrderList } from "@/components/order/order-list";
import { getStoreOrders } from "@/features/store-owner/server-api";
import { ApiError } from "@/lib/fetcher";

export default async function StoreOrdersPage() {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  const orders = await getStoreOrders().catch((error) => {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    return null;
  });
  if (!orders) {
    return (
      <main className="page-shell">
        <div className="error-state">store_owner としてログインすると確認できます。</div>
      </main>
    );
  }

  return (
    <main className="page-shell">
      <div className="page-header">
        <span className="page-kicker">Store owner</span>
        <h1 className="page-title">店舗注文一覧</h1>
        <p className="page-subtitle">
          店舗オーナー向けの注文一覧です。
        </p>
      </div>
      <OrderList orders={orders} basePath="/store/orders" />
    </main>
  );
}
