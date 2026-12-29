import { useState } from "react";
import Badge from "../components/Badge";
import DataTable from "../components/DataTable";
import ErrorNote from "../components/ErrorNote";
import PageHeader from "../components/PageHeader";
import { useAction, useRemote } from "../hooks/useRemote";
import { users, type User } from "../lib/api";
import { count, date } from "../lib/format";

export default function UsersPage({ user: me }: { user: User }) {
  const [page, setPage] = useState(1);
  const remote = useRemote(() => users.list({ page }), [page]);
  const { busy, error, run } = useAction();

  return (
    <>
      <PageHeader title="Utilisateurs" note={remote.data && `${count(remote.data.total)} comptes`} />
      <ErrorNote message={error} />
      <DataTable
        caption="Utilisateurs"
        remote={remote}
        page={page}
        onPageChange={setPage}
        empty="Aucun compte."
        columns={[
          {
            header: "Nom",
            cell: (u) => (
              <>
                <span className="block font-medium">{u.name}</span>
                <span className="text-sm text-ink-soft">{u.email}</span>
              </>
            ),
          },
          { header: "Rôle", cell: (u) => (u.isAdmin ? "Administrateur" : "Client") },
          { header: "Inscription", cell: (u) => date(u.createdAt) },
          {
            header: "Accès",
            cell: (u) => (u.isActive ? <Badge tone="ok">Actif</Badge> : <Badge tone="danger">Désactivé</Badge>),
          },
          {
            header: "Actions",
            align: "right",
            cell: (u) =>
              u.id === me.id ? (
                <span className="text-ink-soft">Votre compte</span>
              ) : (
                <button
                  className="btn"
                  disabled={busy || remote.loading}
                  aria-label={`${u.isActive ? "Désactiver" : "Réactiver"} ${u.name}`}
                  onClick={() => run(() => users.toggleStatus(u.id), remote.reload)}
                >
                  {u.isActive ? "Désactiver" : "Réactiver"}
                </button>
              ),
          },
        ]}
      />
    </>
  );
}
