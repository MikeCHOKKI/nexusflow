import { useState } from "react";
import { PaymentBadge, paymentMethods, paymentStatuses } from "../components/Badge";
import DataTable, { type Column } from "../components/DataTable";
import Dialog from "../components/Dialog";
import ErrorNote from "../components/ErrorNote";
import FilterBar from "../components/FilterBar";
import PageHeader from "../components/PageHeader";
import { useAction, useRemote } from "../hooks/useRemote";
import { payments, type Payment, type PaymentStatus, type User } from "../lib/api";
import { count, date, money, shortId } from "../lib/format";

const filters: PaymentStatus[] = ["completed", "processing", "failed", "refunded"];

function RefundDialog({ payment, onClose, onDone }: { payment: Payment; onClose: () => void; onDone: () => void }) {
  const [reason, setReason] = useState("");
  const { busy, error, run } = useAction();
  return (
    <Dialog title="Rembourser ce paiement ?" onClose={onClose}>
      <p>
        <strong>{money(payment.amount, payment.currency)}</strong> seront rendus au client sur{" "}
        {paymentMethods[payment.method]}, et la commande {shortId(payment.orderId)} sera marquée comme remboursée. Cette
        action est définitive.
      </p>
      <label className="field">
        Motif (facultatif)
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={200} />
      </label>
      <ErrorNote message={error} />
      <div className="flex flex-wrap justify-end gap-2">
        <button className="btn" onClick={onClose}>
          Garder le paiement
        </button>
        <button
          className="btn btn-danger"
          disabled={busy}
          onClick={() => run(() => payments.refund(payment.id, reason.trim()), onDone)}
        >
          {busy ? "Remboursement…" : "Rembourser"}
        </button>
      </div>
    </Dialog>
  );
}

export default function PaymentsPage({ user }: { user: User }) {
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<PaymentStatus | "">("");
  const [refunding, setRefunding] = useState<Payment | null>(null);
  const remote = useRemote(() => payments.list({ page, status }), [page, status]);

  const columns: Column<Payment>[] = [
    { header: "Commande", cell: (p) => shortId(p.orderId) },
    { header: "Date", cell: (p) => date(p.createdAt) },
    {
      header: "Moyen",
      cell: (p) => (
        <>
          <span className="block">{paymentMethods[p.method]}</span>
          <span className="text-sm text-ink-soft">{p.reference ?? "Sans référence"}</span>
        </>
      ),
    },
    { header: "Statut", cell: (p) => <PaymentBadge status={p.status} /> },
    {
      header: "Montant",
      align: "right",
      cell: (p) => <span className="font-medium">{money(p.amount, p.currency)}</span>,
    },
  ];
  if (user.isAdmin) {
    columns.push({
      header: "Actions",
      align: "right",
      cell: (p) =>
        p.status === "completed" && (
          <button
            className="btn"
            aria-label={`Rembourser la commande ${shortId(p.orderId)}`}
            onClick={() => setRefunding(p)}
          >
            Rembourser
          </button>
        ),
    });
  }

  return (
    <>
      <PageHeader title="Paiements" note={remote.data && `${count(remote.data.total)} au total`} />
      <FilterBar
        label="Filtrer par statut"
        all="Tous"
        value={status}
        options={filters.map((s) => [s, paymentStatuses[s][0]])}
        onChange={(value) => {
          setStatus(value);
          setPage(1);
        }}
      />
      <DataTable
        caption="Paiements"
        columns={columns}
        remote={remote}
        page={page}
        onPageChange={setPage}
        empty={status ? "Aucun paiement avec ce statut." : "Aucun paiement pour le moment."}
      />
      {refunding && (
        <RefundDialog
          payment={refunding}
          onClose={() => setRefunding(null)}
          onDone={() => {
            setRefunding(null);
            remote.reload();
          }}
        />
      )}
    </>
  );
}
