import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { OrderList } from "@/components/order/order-list";
import { getCourierOrders } from "@/features/courier/server-api";
import { ApiError } from "@/lib/fetcher";

export default async function CourierOrdersPage() {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  const orders = await getCourierOrders().catch((error) => {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    return null;
  });
  if (!orders) {
    return (
      <main className="page-shell">
        <div className="error-state">courier としてログインすると確認できます。</div>
      </main>
    );
  }

  return (
    <main className="page-shell">
      <div className="page-header">
        <span className="page-kicker">Courier</span>
        <h1 className="page-title">配達可能注文一覧</h1>
        <p className="page-subtitle">
          配達員向けの注文一覧です。
        </p>
      </div>
      <OrderList orders={orders} basePath="/courier/orders" />
    </main>
  );
}
