import { CaretLeft, CaretRight } from "@phosphor-icons/react";
import type { ReactNode } from "react";
import type { Page } from "../lib/api";
import ErrorNote from "./ErrorNote";

export interface Column<T> {
  header: string;
  cell: (item: T) => ReactNode;
  align?: "right";
}

interface DataTableProps<T> {
  caption: string;
  columns: Column<T>[];
  remote: { data?: Page<T>; error?: string; loading: boolean; reload: () => void };
  page: number;
  onPageChange: (page: number) => void;
  empty: string;
}

const cellClass = (align?: "right") => `whitespace-nowrap px-4 py-3 ${align === "right" ? "text-right" : "text-left"}`;

export default function DataTable<T extends { id: string }>(props: DataTableProps<T>) {
  const { caption, columns, remote, page, onPageChange, empty } = props;
  const { data, error, loading, reload } = remote;
  if (error) return <ErrorNote message={error} onRetry={reload} />;

  return (
    <div className="panel" aria-busy={loading}>
      {/* relative : garde les textes « sr-only » dans le cadre qui défile. */}
      <div className="relative overflow-x-auto">
        <table className={`w-full transition-opacity ${data && loading ? "opacity-60" : ""}`}>
          <caption className="sr-only">{caption}</caption>
          <thead>
            <tr className="border-b-2 border-ink">
              {columns.map(({ header, align }) => (
                <th key={header} scope="col" className={`${cellClass(align)} font-semibold`}>
                  {header === "Actions" ? <span className="sr-only">{header}</span> : header}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-line">
            {data?.items.map((item) => (
              <tr key={item.id} className="hover:bg-surface">
                {columns.map(({ header, cell, align }) => (
                  <td key={header} className={cellClass(align)}>
                    {cell(item)}
                  </td>
                ))}
              </tr>
            ))}
            {!data &&
              Array.from({ length: 5 }, (_, row) => (
                <tr key={row}>
                  {columns.map(({ header }) => (
                    <td key={header} className="px-4 py-4">
                      <div className="placeholder h-4 w-3/4" />
                    </td>
                  ))}
                </tr>
              ))}
          </tbody>
        </table>
      </div>
      {data?.items.length === 0 && <p className="px-4 py-14 text-center text-ink-soft">{empty}</p>}

      {data && data.totalPages > 1 && (
        <div className="flex items-center justify-between border-t border-line py-2 pl-4 pr-2">
          <span className="text-ink-soft">
            Page {page} sur {data.totalPages}
          </span>
          <div className="flex">
            <button
              className="btn btn-icon"
              aria-label="Page précédente"
              disabled={page <= 1}
              onClick={() => onPageChange(page - 1)}
            >
              <CaretLeft size={18} />
            </button>
            <button
              className="btn btn-icon"
              aria-label="Page suivante"
              disabled={page >= data.totalPages}
              onClick={() => onPageChange(page + 1)}
            >
              <CaretRight size={18} />
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
