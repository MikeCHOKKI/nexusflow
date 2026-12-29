import { CheckCircle, XCircle } from "@phosphor-icons/react";
import { OrderBadge, PaidBadge } from "../components/Badge";
import DataTable from "../components/DataTable";
import ErrorNote from "../components/ErrorNote";
import OrdersChart from "../components/OrdersChart";
import PageHeader from "../components/PageHeader";
import { useRemote } from "../hooks/useRemote";
import { dashboard } from "../lib/api";
import { count, date, money, shortId } from "../lib/format";

const Missing = () => <span className="font-sans text-base font-semibold tracking-normal text-danger">Indisponible</span>;

export default function DashboardPage() {
  const { data, error, loading, reload } = useRemote(dashboard.stats, []);
  const title = <PageHeader title="Tableau de bord" note="Chiffres lus à l'instant dans les services." />;

  if (error) {
    return (
      <>
        {title}
        <ErrorNote message={error} onRetry={reload} />
      </>
    );
  }
  if (!data) {
    return (
      <>
        {title}
        <div className="placeholder h-44" aria-label="Chargement" />
        <div className="placeholder h-80" />
      </>
    );
  }

  const totals: [string, number | null][] = [
    ["Commandes", data.totalOrders],
    ["Produits", data.totalProducts],
    ["Comptes", data.totalUsers],
  ];
  const recent = data.recentOrders && { items: data.recentOrders, total: data.recentOrders.length, totalPages: 1 };

  return (
    <>
      {title}

      <section aria-label="Totaux" className="panel grid gap-x-12 gap-y-6 p-6 lg:grid-cols-[3fr_2fr] lg:p-8">
        <div>
          <h2 className="font-sans text-base font-medium tracking-normal text-ink-soft">Argent encaissé</h2>
          <p className="mt-2 font-display text-4xl font-bold tracking-tight md:text-5xl">
            {data.totalRevenue === null ? <Missing /> : money(data.totalRevenue)}
          </p>
          <p className="mt-3 text-ink-soft">Paiements acceptés, sans les remboursements.</p>
        </div>
        <dl className="grid content-center gap-3">
          {totals.map(([label, value]) => (
            <div key={label} className="ledger-row">
              <dt>{label}</dt>
              <dd className="text-xl font-semibold">{value === null ? <Missing /> : count(value)}</dd>
            </div>
          ))}
        </dl>
      </section>

      <div className="grid gap-6 lg:grid-cols-[5fr_3fr]">
        <section className="panel grid content-start gap-5 p-6">
          <h2 className="text-lg">Commandes des 7 derniers jours</h2>
          {data.ordersTrend ? <OrdersChart days={data.ordersTrend} /> : <Missing />}
        </section>

        <section className="panel grid content-start gap-4 p-6">
          <h2 className="text-lg">Services</h2>
          <ul className="grid gap-3">
            {data.services.map(({ name, status, latencyMs }) => (
              <li key={name} className="flex items-center gap-2.5">
                {status === "up" ? (
                  <CheckCircle size={20} weight="fill" className="text-ok" aria-hidden />
                ) : (
                  <XCircle size={20} weight="fill" className="text-danger" aria-hidden />
                )}
                <span className="flex-1">{name}</span>
                <span className={status === "up" ? "text-ink-soft" : "font-semibold text-danger"}>
                  {status === "up" ? `${latencyMs || "< 1"} ms` : "Ne répond pas"}
                </span>
              </li>
            ))}
          </ul>
          <p className="text-sm text-ink-soft">Temps de réponse mesuré en chargeant cette page.</p>
        </section>
      </div>

      <section className="grid gap-3">
        <h2 className="text-lg">Dernières commandes</h2>
        {recent ? (
          <DataTable
            caption="Dernières commandes"
            columns={[
              { header: "Commande", cell: (o) => shortId(o.id) },
              { header: "Client", cell: (o) => o.customerName ?? "Nom inconnu" },
              { header: "Date", cell: (o) => date(o.createdAt) },
              { header: "Statut", cell: (o) => <OrderBadge status={o.status} /> },
              { header: "Paiement", cell: (o) => <PaidBadge order={o} /> },
              { header: "Total", align: "right", cell: (o) => money(o.total, o.currency) },
            ]}
            remote={{ data: recent, loading, reload }}
            page={1}
            onPageChange={() => {}}
            empty="Aucune commande pour le moment."
          />
        ) : (
          <Missing />
        )}
      </section>
    </>
  );
}
