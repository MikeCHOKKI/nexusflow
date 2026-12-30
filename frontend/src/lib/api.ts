/* L'API renvoie les énumérations en nombres, omet les champs à zéro et range les
   dates dans `metadata`. Tout est converti ici, sans jamais compléter par une
   valeur inventée : ce qui manque vaut null et l'écran le dit. */

const BASE_URL = "/api/v1";
const TOKEN_KEY = "nexusflow_token";
export const PAGE_SIZE = 20;
const MAX_WAIT_MS = 15_000;

/* ─── Types de l'interface ─── */
export interface User {
  id: string;
  email: string;
  name: string;
  isAdmin: boolean;
  isActive: boolean;
  createdAt: string | null;
}

export interface Product {
  id: string;
  name: string;
  description: string;
  price: number;
  currency: string;
  stock: number;
  category: string;
  isActive: boolean;
}

export interface ProductInput {
  name: string;
  description: string;
  price: number;
  stock: number;
  category: string;
  is_active?: boolean;
}

export const ORDER_STATUSES = [
  "pending", "confirmed", "processing", "shipped", "delivered", "cancelled", "refunded",
] as const;
export type OrderStatus = (typeof ORDER_STATUSES)[number];

export interface Order {
  id: string;
  customerName: string | null;
  customerEmail: string | null;
  items: { productId: string; name: string; quantity: number; unitPrice: number }[];
  total: number;
  currency: string;
  status: OrderStatus;
  paid: boolean;
  shippingAddress: string;
  createdAt: string | null;
}

// L'ordre est celui des numéros de protos/payment.proto.
const METHODS = ["unknown", "orange_money", "mtn_momo", "wave", "visa", "mastercard"] as const;
export const PAYMENT_STATUSES = ["unknown", "initiated", "processing", "completed", "failed", "refunded"] as const;
export type PaymentMethod = (typeof METHODS)[number];
export type PaymentStatus = (typeof PAYMENT_STATUSES)[number];

export interface Payment {
  id: string;
  orderId: string;
  amount: number;
  currency: string;
  method: PaymentMethod;
  status: PaymentStatus;
  reference: string | null;
  createdAt: string | null;
}

export interface Page<T> {
  items: T[];
  total: number;
  totalPages: number;
}

/** null : le service qui détient ce chiffre n'a pas répondu. */
export interface DashboardStats {
  totalProducts: number | null;
  totalOrders: number | null;
  totalRevenue: number | null;
  totalUsers: number | null;
  ordersTrend: { date: string; count: number }[] | null;
  recentOrders: Order[] | null;
  services: ServiceState[];
}

/** down sans dépendance manquante : le service n'a pas répondu du tout. */
export interface ServiceState {
  name: string;
  status: "up" | "degraded" | "down";
  latencyMs: number;
  missing: string[];
}

/* ─── Session ─── */
let sessionExpired = () => {};
export const onSessionExpired = (callback: () => void) => {
  sessionExpired = callback;
};
export const hasToken = () => localStorage.getItem(TOKEN_KEY) !== null;
export const clearToken = () => localStorage.removeItem(TOKEN_KEY);

/* ─── Erreurs ─── */
const KNOWN_MESSAGES: Record<string, string> = {
  "invalid email or password": "E-mail ou mot de passe incorrect.",
  "only a completed payment can be refunded": "Seul un paiement accepté peut être remboursé.",
  "cannot toggle your own status": "Vous ne pouvez pas désactiver votre propre compte.",
};

function explain(status: number, message: string): string {
  if (KNOWN_MESSAGES[message]) return KNOWN_MESSAGES[message];
  if (status === 401) return "Votre session a expiré. Reconnectez-vous.";
  if (status === 403) return "Cette action est réservée à un administrateur.";
  if (status === 404) return "Cet élément n'existe plus.";
  if (status === 429) return "Trop de demandes en peu de temps. Réessayez dans une minute.";
  if (status >= 502) return "Le service ne répond pas. Réessayez dans un instant.";
  if (status >= 500) return "Le serveur a rencontré une erreur. Rien n'a été confirmé.";
  return message ? `Demande refusée : ${message}` : "Demande refusée par le serveur.";
}

export const messageOf = (error: unknown) =>
  error instanceof Error ? error.message : "Une erreur inattendue est survenue.";

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  const token = localStorage.getItem(TOKEN_KEY);
  if (token) headers.Authorization = `Bearer ${token}`;

  // La passerelle répond en 8 s au pire ; au-delà, elle est injoignable.
  const abort = new AbortController();
  const timer = setTimeout(() => abort.abort(), MAX_WAIT_MS);
  let response: Response;
  try {
    response = await fetch(BASE_URL + path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: abort.signal,
    });
  } catch {
    if (!abort.signal.aborted) throw new Error("Le serveur est injoignable. Vérifiez votre connexion.");
    const harmless = method === "GET" || path === "/auth/login";
    throw new Error(
      "Le serveur met trop de temps à répondre. " +
        (harmless ? "Réessayez dans un instant." : "Vérifiez si l'action a eu lieu avant de recommencer."),
    );
  } finally {
    clearTimeout(timer);
  }
  if (response.status === 204) return undefined as T;

  const envelope = (await response.json().catch(() => null)) as { data?: unknown } | null;
  if (!response.ok || !envelope) {
    if (response.status === 401 && token) {
      clearToken();
      sessionExpired();
    }
    const { message = "" } = (envelope?.data ?? {}) as { message?: string };
    const status = response.ok ? 502 : response.status;
    // Pour une panne, l'identifiant de la demande mène aux lignes de journal.
    const reference = status >= 500 && response.headers.get("X-Request-ID");
    throw new Error(explain(status, message) + (reference ? ` Référence : ${reference}` : ""));
  }
  return envelope.data as T;
}

/* ─── Conversions ─── */
type Raw = Record<string, unknown>;
const text = (value: unknown) => (typeof value === "string" ? value : "");
const textOrNull = (value: unknown) => text(value) || null;
const number = (value: unknown) => Number(value ?? 0);
const list = (value: unknown) => (Array.isArray(value) ? (value as Raw[]) : []);

/** PostgreSQL écrit « 2026-12-29 10:05:00.123456+00 », que Safari et Firefox refusent. */
export function toDate(value: unknown): string | null {
  const iso = text(value).replace(" ", "T").replace(/\.\d+/, "").replace(/([+-]\d{2})$/, "$1:00");
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? null : date.toISOString();
}
const createdAt = (raw: Raw) => toDate((raw.metadata as Raw | undefined)?.created_at ?? raw.created_at);

const toUser = (u: Raw): User => ({
  id: text(u.id),
  email: text(u.email),
  name: text(u.name) || text(u.email),
  isAdmin: u.role === "admin",
  isActive: u.is_active === true,
  createdAt: createdAt(u),
});

const toProduct = (p: Raw): Product => ({
  id: text(p.id),
  name: text(p.name),
  description: text(p.description),
  price: number(p.price),
  currency: text(p.currency),
  stock: number(p.stock),
  category: text(p.category),
  isActive: p.is_active === true,
});

const toOrder = (o: Raw): Order => ({
  id: text(o.id),
  customerName: textOrNull(o.customer_name),
  customerEmail: textOrNull(o.customer_email),
  items: list(o.items).map((item) => ({
    productId: text(item.product_id),
    name: text(item.product_name),
    quantity: number(item.quantity),
    unitPrice: number(item.unit_price),
  })),
  total: number(o.total_amount),
  currency: text(o.currency),
  status: text(o.status) as OrderStatus,
  paid: Boolean(o.payment_id),
  shippingAddress: text(o.shipping_address),
  createdAt: createdAt(o),
});

const toPayment = (p: Raw): Payment => ({
  id: text(p.id),
  orderId: text(p.order_id),
  amount: number(p.amount),
  currency: text(p.currency),
  method: METHODS[number(p.method)] ?? "unknown",
  status: PAYMENT_STATUSES[number(p.status)] ?? "unknown",
  reference: textOrNull(p.transaction_ref),
  createdAt: createdAt(p),
});

function toPage<T>(raw: Raw, key: string, convert: (item: Raw) => T): Page<T> {
  const total = number((raw.pagination as Raw | undefined)?.total);
  return { items: list(raw[key]).map(convert), total, totalPages: Math.ceil(total / PAGE_SIZE) };
}

function query(params: Record<string, string | number>): string {
  const filled = Object.entries(params).filter(([, value]) => value !== "");
  return new URLSearchParams([...filled.map(([k, v]) => [k, String(v)]), ["limit", String(PAGE_SIZE)]]).toString();
}

/* ─── Appels ─── */
export const auth = {
  async login(email: string, password: string): Promise<User> {
    clearToken();
    const raw = await request<{ token: string; user: Raw }>("POST", "/auth/login", { email, password });
    localStorage.setItem(TOKEN_KEY, raw.token);
    return toUser(raw.user);
  },
  me: async () => toUser(await request<Raw>("GET", "/auth/me")),
};

export const products = {
  async list(params: { page: number; search: string; category: string }) {
    const raw = await request<Raw>("GET", `/products?${query(params)}`);
    return { ...toPage(raw, "products", toProduct), categories: (raw.categories ?? []) as string[] };
  },
  create: (input: ProductInput) => request<Raw>("POST", "/products", input),
  update: (id: string, input: ProductInput) => request<Raw>("PUT", `/products/${id}`, input),
  remove: (id: string) => request<void>("DELETE", `/products/${id}`),
};

export const orders = {
  list: async (params: { page: number; status: OrderStatus | "" }) =>
    toPage(await request<Raw>("GET", `/orders?${query(params)}`), "orders", toOrder),
  setStatus: async (id: string, status: OrderStatus) =>
    toOrder(await request<Raw>("PUT", `/orders/${id}/status`, { status })),
};

export const payments = {
  async list({ page, status }: { page: number; status: PaymentStatus | "" }) {
    const filter = status && `PAYMENT_${status.toUpperCase()}`;
    return toPage(await request<Raw>("GET", `/payments?${query({ page, status: filter })}`), "payments", toPayment);
  },
  refund: (id: string, reason: string) => request<Raw>("POST", `/payments/${id}/refund`, { reason }),
};

export const users = {
  list: async (params: { page: number }) =>
    toPage(await request<Raw>("GET", `/users?${query(params)}`), "users", toUser),
  toggleStatus: (id: string) => request<Raw>("PATCH", `/users/${id}/toggle-status`),
};

export const dashboard = {
  async stats(): Promise<DashboardStats> {
    const raw = await request<DashboardStats & { recentOrders: Raw[] | null }>("GET", "/dashboard/stats");
    return { ...raw, recentOrders: raw.recentOrders?.map(toOrder) ?? null };
  },
};
