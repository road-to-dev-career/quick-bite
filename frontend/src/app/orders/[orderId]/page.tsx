import Link from "next/link";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { OrderDetail } from "@/components/order/order-detail";
import { getOrder } from "@/features/order/server-api";
import { ApiError } from "@/lib/fetcher";

type OrderDetailPageProps = {
  params: Promise<{
    orderId: string;
  }>;
};

export default async function OrderDetailPage({
  params,
}: OrderDetailPageProps) {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  const { orderId } = await params;

  try {
    const order = await getOrder(orderId);

    return (
      <main
        style={{
          maxWidth: "1120px",
          margin: "0 auto",
          padding: "32px 24px 48px",
        }}
      >
        <div style={{ marginBottom: "20px" }}>
          <Link
            href="/orders"
            style={{ color: "var(--primary)", fontSize: "14px", fontWeight: 600 }}
          >
            注文履歴へ戻る
          </Link>
        </div>
        <OrderDetail order={order} />
      </main>
    );
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    redirect("/orders");
  }
}
