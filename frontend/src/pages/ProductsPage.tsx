import { PencilSimple, Plus, TrashSimple } from "@phosphor-icons/react";
import { useEffect, useState, type FormEvent } from "react";
import Badge from "../components/Badge";
import DataTable, { type Column } from "../components/DataTable";
import Dialog from "../components/Dialog";
import ErrorNote from "../components/ErrorNote";
import PageHeader from "../components/PageHeader";
import { useAction, useRemote } from "../hooks/useRemote";
import { products, type Product, type User } from "../lib/api";
import { count, money } from "../lib/format";

const LOW_STOCK = 5;

function ProductForm({ product, categories, onClose, onDone }: {
  product?: Product;
  categories: string[];
  onClose: () => void;
  onDone: () => void;
}) {
  const { busy, error, run } = useAction();

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const field = (name: string) => String(form.get(name) ?? "").trim();
    const input = {
      name: field("name"),
      description: field("description"),
      price: Number(field("price")),
      stock: Number(field("stock")),
      category: field("category"),
    };
    run(
      () =>
        product
          ? products.update(product.id, { ...input, is_active: form.has("active") })
          : products.create(input),
      onDone,
    );
  };

  return (
    <Dialog title={product ? "Modifier le produit" : "Nouveau produit"} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-5">
        <label className="field">
          Nom
          <input name="name" defaultValue={product?.name} required maxLength={255} />
        </label>
        <label className="field">
          Description
          <textarea name="description" defaultValue={product?.description} rows={3} />
        </label>
        <div className="grid gap-5 sm:grid-cols-2">
          <label className="field">
            Prix ({product && product.currency !== "XOF" ? product.currency : "FCFA"})
            <input name="price" type="number" min="0.01" step="0.01" defaultValue={product?.price} required />
          </label>
          <label className="field">
            Stock
            <input name="stock" type="number" min="0" step="1" defaultValue={product?.stock ?? 0} required />
          </label>
        </div>
        <label className="field">
          Catégorie
          <input name="category" list="categories" defaultValue={product?.category} required maxLength={100} />
          <datalist id="categories">
            {categories.map((category) => (
              <option key={category} value={category} />
            ))}
          </datalist>
        </label>
        {product && (
          <label className="flex min-h-11 items-center gap-3 font-semibold">
            <input
              name="active"
              type="checkbox"
              defaultChecked={product.isActive}
              className="size-5 accent-accent"
            />
            En vente
          </label>
        )}
        <ErrorNote message={error} />
        <div className="flex flex-wrap justify-end gap-2">
          <button type="button" className="btn" onClick={onClose}>
            Fermer sans enregistrer
          </button>
          <button className="btn btn-main" disabled={busy}>
            {busy ? "Enregistrement…" : "Enregistrer"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}

function DeleteDialog({ product, onClose, onDone }: { product: Product; onClose: () => void; onDone: () => void }) {
  const { busy, error, run } = useAction();
  return (
    <Dialog title="Supprimer ce produit ?" onClose={onClose}>
      <p>
        <strong>{product.name}</strong> disparaîtra du catalogue, sans retour possible. Les commandes déjà passées gardent
        son nom et son prix.
      </p>
      <ErrorNote message={error} />
      <div className="flex flex-wrap justify-end gap-2">
        <button className="btn" onClick={onClose}>
          Garder le produit
        </button>
        <button
          className="btn btn-danger"
          disabled={busy}
          onClick={() => run(() => products.remove(product.id), onDone)}
        >
          {busy ? "Suppression…" : "Supprimer"}
        </button>
      </div>
    </Dialog>
  );
}

export default function ProductsPage({ user }: { user: User }) {
  const [page, setPage] = useState(1);
  const [typed, setTyped] = useState("");
  const [search, setSearch] = useState("");
  const [category, setCategory] = useState("");
  const [form, setForm] = useState<{ product?: Product } | null>(null);
  const [deleting, setDeleting] = useState<Product | null>(null);
  const remote = useRemote(() => products.list({ page, search, category }), [page, search, category]);
  const categories = remote.data?.categories ?? [];

  // Une demande quand la saisie s'arrête, pas une par lettre.
  useEffect(() => {
    const timer = setTimeout(() => {
      setSearch(typed.trim());
      setPage(1);
    }, 300);
    return () => clearTimeout(timer);
  }, [typed]);

  const columns: Column<Product>[] = [
    { header: "Produit", cell: (p) => <span className="font-medium">{p.name}</span> },
    { header: "Catégorie", cell: (p) => p.category },
    {
      header: "État",
      cell: (p) => (p.isActive ? <Badge tone="ok">En vente</Badge> : <Badge tone="quiet">Retiré</Badge>),
    },
    {
      header: "Stock",
      align: "right",
      cell: (p) => {
        if (p.stock === 0) return <Badge tone="danger">Épuisé</Badge>;
        return p.stock <= LOW_STOCK ? <Badge tone="wait">{`Plus que ${p.stock}`}</Badge> : count(p.stock);
      },
    },
    {
      header: "Prix",
      align: "right",
      cell: (p) => <span className="font-medium">{money(p.price, p.currency)}</span>,
    },
  ];
  if (user.isAdmin) {
    columns.push({
      header: "Actions",
      align: "right",
      cell: (p) => (
        <span className="inline-flex">
          <button className="btn btn-icon" aria-label={`Modifier ${p.name}`} onClick={() => setForm({ product: p })}>
            <PencilSimple size={20} />
          </button>
          <button
            className="btn btn-icon text-danger"
            aria-label={`Supprimer ${p.name}`}
            onClick={() => setDeleting(p)}
          >
            <TrashSimple size={20} />
          </button>
        </span>
      ),
    });
  }

  const filtered = search || category;
  return (
    <>
      <PageHeader title="Produits" note={remote.data && `${count(remote.data.total)} ${filtered ? "trouvés" : "au catalogue"}`}>
        {user.isAdmin && (
          <button className="btn btn-main" onClick={() => setForm({})}>
            <Plus size={18} weight="bold" aria-hidden />
            Ajouter un produit
          </button>
        )}
      </PageHeader>

      <div className="grid gap-4 sm:grid-cols-[1fr_15rem]">
        <label className="field">
          Rechercher un produit
          <input type="search" value={typed} onChange={(e) => setTyped(e.target.value)} placeholder="Nom du produit" />
        </label>
        <label className="field">
          Catégorie
          <select
            value={category}
            onChange={(e) => {
              setCategory(e.target.value);
              setPage(1);
            }}
          >
            <option value="">Toutes</option>
            {(category && !categories.includes(category) ? [category, ...categories] : categories).map((name) => (
              <option key={name}>{name}</option>
            ))}
          </select>
        </label>
      </div>

      <DataTable
        caption="Produits"
        columns={columns}
        remote={remote}
        page={page}
        onPageChange={setPage}
        empty={filtered ? "Aucun produit ne correspond à cette recherche." : "Le catalogue est vide."}
      />
      {form && (
        <ProductForm
          product={form.product}
          categories={categories}
          onClose={() => setForm(null)}
          onDone={() => {
            setForm(null);
            remote.reload();
          }}
        />
      )}
      {deleting && (
        <DeleteDialog
          product={deleting}
          onClose={() => setDeleting(null)}
          onDone={() => {
            setDeleting(null);
            remote.reload();
          }}
        />
      )}
    </>
  );
}
