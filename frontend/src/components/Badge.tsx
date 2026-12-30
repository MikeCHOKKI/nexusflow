import type { Order, OrderStatus, PaymentMethod, PaymentStatus } from "../lib/api";

const tones = {
  ok: "text-ok bg-ok/10",
  wait: "text-wait bg-wait/10",
  info: "text-info bg-info/10",
  danger: "text-danger bg-danger/10",
  quiet: "text-ink-soft bg-sunken",
};
type Tone = keyof typeof tones;

export default function Badge({ tone, children }: { tone: Tone; children: string }) {
  return (
    <span className={`inline-block whitespace-nowrap rounded px-2 py-0.5 text-sm font-semibold ${tones[tone]}`}>
      {children}
    </span>
  );
}

export const orderStatuses: Record<OrderStatus, [string, Tone]> = {
  pending: ["En attente", "wait"],
  confirmed: ["Confirmée", "info"],
  processing: ["En préparation", "info"],
  shipped: ["Expédiée", "info"],
  delivered: ["Livrée", "ok"],
  cancelled: ["Annulée", "danger"],
  refunded: ["Remboursée", "quiet"],
};

export const paymentStatuses: Record<PaymentStatus, [string, Tone]> = {
  unknown: ["Inconnu", "quiet"],
  initiated: ["Commencé", "wait"],
  processing: ["En cours", "wait"],
  completed: ["Payé", "ok"],
  failed: ["Refusé", "danger"],
  refunded: ["Remboursé", "quiet"],
};

export const paymentMethods: Record<PaymentMethod, string> = {
  unknown: "Inconnu",
  orange_money: "Orange Money",
  mtn_momo: "MTN MoMo",
  wave: "Wave",
  visa: "Visa",
  mastercard: "Mastercard",
};

export function OrderBadge({ status }: { status: OrderStatus }) {
  const [label, tone] = orderStatuses[status];
  return <Badge tone={tone}>{label}</Badge>;
}

export function PaymentBadge({ status }: { status: PaymentStatus }) {
  const [label, tone] = paymentStatuses[status];
  return <Badge tone={tone}>{label}</Badge>;
}

export function PaidBadge({ order }: { order: Order }) {
  if (!order.paid) return <Badge tone="quiet">Non payée</Badge>;
  return order.status === "refunded" ? <Badge tone="quiet">Argent rendu</Badge> : <Badge tone="ok">Payée</Badge>;
}
