import { vi } from "vitest";

type Answer = [status: number, data?: unknown];
export type Routes = Record<string, Answer | ((body: unknown) => Answer)>;

export const admin = { id: "a1", name: "Admin Nexus", email: "admin@nexusflow.local", role: "admin", is_active: true };
export const alice = { id: "a2", name: "Alice Koné", email: "alice@example.com", role: "customer", is_active: true };

// Réponses copiées de la vraie passerelle : dates dans metadata, énumérations en
// nombres, champs à zéro absents.
export const phone = {
  id: "b0000000-0000-0000-0000-000000000001",
  name: "Smartphone Pro X",
  price: 450000,
  currency: "XOF",
  category: "Électronique",
  stock: 50,
  is_active: true,
  metadata: { created_at: "2026-12-29 10:00:00.123456+00:00", updated_at: "2026-12-29 10:00:00.123456+00:00" },
};
export const unpaidOrder = {
  id: "c0000000-0000-0000-0000-000000000001",
  user_id: "a2",
  total_amount: 450000,
  currency: "XOF",
  status: "pending",
  shipping_address: "Cotonou",
  payment_id: null,
  customer_name: "Alice Koné",
  customer_email: "alice@example.com",
  created_at: "2026-12-29 10:05:00.123456+00",
  updated_at: "2026-12-29 10:05:00.123456+00",
  items: [{ product_id: phone.id, product_name: phone.name, quantity: 1, unit_price: 450000, total_price: 450000 }],
};
export const payment = {
  id: "d0000000-0000-0000-0000-000000000001",
  order_id: unpaidOrder.id,
  user_id: "a2",
  amount: 450000,
  currency: "XOF",
  method: 1,
  status: 3,
  transaction_ref: "OM-123",
  metadata: { created_at: "2026-12-29T10:06:00Z", updated_at: "2026-12-29T10:06:00Z" },
};
const pagination = { page: 1, limit: 20, total: 1 };

const defaults: Routes = {
  "GET /auth/me": [200, admin],
  "GET /products": [200, { products: [phone], categories: ["Audio", "Électronique"], pagination }],
  "GET /orders": [200, { orders: [unpaidOrder], pagination: { ...pagination, total_pages: 1 } }],
  "GET /payments": [200, { payments: [payment], pagination, total_amount: 450000 }],
  "GET /users": [200, { users: [admin, alice], pagination: { ...pagination, total: 2 } }],
  "GET /dashboard/stats": [200, {
    totalProducts: 5, totalOrders: 2, totalRevenue: 450000, totalUsers: 3,
    ordersTrend: [{ date: "2026-12-29", count: 2 }],
    recentOrders: [unpaidOrder],
    services: [{ name: "service-order", status: "up", latencyMs: 7, missing: [] }],
  }],
};

/** Remplace la passerelle. Rend la liste des appels reçus. */
export function fakeServer(routes: Routes = {}) {
  const all = { ...defaults, ...routes };
  const calls: { route: string; url: string; body: unknown }[] = [];
  vi.stubGlobal("fetch", async (input: string, init: RequestInit = {}) => {
    const url = input.replace("/api/v1", "");
    const route = `${init.method ?? "GET"} ${url.split("?")[0]}`;
    const body = init.body ? JSON.parse(String(init.body)) : undefined;
    calls.push({ route, url, body });
    const answer = all[route];
    if (!answer) throw new TypeError("Failed to fetch");
    const [status, data] = typeof answer === "function" ? answer(body) : answer;
    if (status === 204) return new Response(null, { status });
    return new Response(JSON.stringify({ success: status < 300, data, error: "" }), {
      status,
      headers: { "X-Request-ID": "5f3a9c0be1d2f467" },
    });
  });
  return calls;
}

export const refusal = (status: number, message: string): Answer => [status, { message }];
