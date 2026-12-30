import { useState } from "react";
import { OrderBadge, orderStatuses, PaidBadge } from "../components/Badge";
import DataTable, { type Column } from "../components/DataTable";
import Dialog from "../components/Dialog";
import ErrorNote from "../components/ErrorNote";
import FilterBar from "../components/FilterBar";
import PageHeader from "../components/PageHeader";
import { useAction, useRemote } from "../hooks/useRemote";
import { ORDER_STATUSES, orders, type Order, type OrderStatus, type User } from "../lib/api";
import { count, date, dateTime, money, shortId } from "../lib/format";

const steps: OrderStatus[] = ["pending", "confirmed", "processing", "shipped", "delivered"];

function OrderDialog({ order, editable, onClose, onChange }: {
  order: Order;
  editable: boolean;
  onClose: () => void;
  onChange: (order: Order) => void;
}) {
  const { busy, error, run } = useAction();
  const [cancelling, setCancelling] = useState(false);
  const closed = order.status === "cancelled" || order.status === "refunded";
  const setStatus = (status: OrderStatus) => run(() => orders.setStatus(order.id, status), onChange);

  return (
    <Dialog title={`Commande ${shortId(order.id)}`} onClose={onClose} width="40rem">
      <div className="flex flex-wrap items-center gap-2">
        <OrderBadge status={order.status} />
        <PaidBadge order={order} />
        <span className="ml-auto text-ink-soft">{dateTime(order.createdAt)}</span>
      </div>

      <dl className="grid gap-4 sm:grid-cols-2">
        <div>
          <dt className="text-ink-soft">Client</dt>
          <dd className="font-medium">{order.customerName ?? "Nom inconnu"}</dd>
          <dd className="break-words">{order.customerEmail}</dd>
        </div>
        <div>
          <dt className="text-ink-soft">Livraison</dt>
          <dd className="font-medium">{order.shippingAddress || "Adresse absente"}</dd>
        </div>
      </dl>

      <div className="grid gap-2 border-y border-line py-4">
        {order.items.map((item) => (
          <div key={item.productId} className="ledger-row">
            <span>
              {item.quantity} × {item.name}
            </span>
            <span>{money(item.quantity * item.unitPrice, order.currency)}</span>
          </div>
        ))}
        <div className="ledger-row text-lg font-semibold">
          <span>Total</span>
          <span>{money(order.total, order.currency)}</span>
        </div>
      </div>

      <ErrorNote message={error} />

      {editable && closed && <p className="text-ink-soft">Cette commande est close : son statut ne change plus.</p>}
      {editable && !closed && !cancelling && (
        <div className="grid gap-3">
          <h3 className="text-base">Changer le statut</h3>
          <div className="flex flex-wrap gap-2">
            {steps
              .filter((status) => status !== order.status)
              .map((status) => (
                <button key={status} className="btn" disabled={busy} onClick={() => setStatus(status)}>
                  {orderStatuses[status][0]}
                </button>
              ))}
          </div>
          {order.paid ? (
            <p className="text-ink-soft">Déjà payée : pour l'annuler, remboursez-la depuis la page Paiements.</p>
          ) : (
            <button className="btn justify-self-start text-danger" onClick={() => setCancelling(true)}>
              Annuler la commande
            </button>
          )}
        </div>
      )}
      {editable && !closed && cancelling && (
        <div className="grid gap-3">
          <p className="font-medium">
            Annuler cette commande ? Les articles retournent en stock et elle ne pourra pas être rouverte.
          </p>
          <div className="flex flex-wrap gap-2">
            <button className="btn btn-danger" disabled={busy} onClick={() => setStatus("cancelled")}>
              Oui, annuler la commande
            </button>
            <button className="btn" disabled={busy} onClick={() => setCancelling(false)}>
              Garder la commande
            </button>
          </div>
        </div>
      )}
    </Dialog>
  );
}

export default function OrdersPage({ user }: { user: User }) {
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<OrderStatus | "">("");
  const [opened, setOpened] = useState<Order | null>(null);
  const remote = useRemote(() => orders.list({ page, status }), [page, status]);

  const customer: Column<Order> = {
    header: "Client",
    cell: (o) => (
      <>
        <span className="block font-medium">{o.customerName ?? "Nom inconnu"}</span>
        <span className="text-sm text-ink-soft">{o.customerEmail}</span>
      </>
    ),
  };
  const columns: Column<Order>[] = [
    { header: "Commande", cell: (o) => shortId(o.id) },
    ...(user.isAdmin ? [customer] : []),
    { header: "Date", cell: (o) => date(o.createdAt) },
    { header: "Statut", cell: (o) => <OrderBadge status={o.status} /> },
    { header: "Paiement", cell: (o) => <PaidBadge order={o} /> },
    {
      header: "Total",
      align: "right",
      cell: (o) => <span className="font-medium">{money(o.total, o.currency)}</span>,
    },
    {
      header: "Actions",
      align: "right",
      cell: (o) => (
        <button className="btn" aria-label={`Ouvrir la commande ${shortId(o.id)}`} onClick={() => setOpened(o)}>
          Ouvrir
        </button>
      ),
    },
  ];

  return (
    <>
      <PageHeader title="Commandes" note={remote.data && `${count(remote.data.total)} au total`} />
      <FilterBar
        label="Filtrer par statut"
        value={status}
        options={ORDER_STATUSES.map((s) => [s, orderStatuses[s][0]])}
        onChange={(value) => {
          setStatus(value);
          setPage(1);
        }}
      />
      <DataTable
        caption="Commandes"
        columns={columns}
        remote={remote}
        page={page}
        onPageChange={setPage}
        empty={status ? "Aucune commande avec ce statut." : "Aucune commande pour le moment."}
      />
      {opened && (
        <OrderDialog
          key={opened.status}
          order={opened}
          editable={user.isAdmin}
          onClose={() => setOpened(null)}
          onChange={(order) => {
            setOpened(order);
            remote.reload();
          }}
        />
      )}
    </>
  );
}
