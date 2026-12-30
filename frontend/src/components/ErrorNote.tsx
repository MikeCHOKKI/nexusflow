import { WarningCircle } from "@phosphor-icons/react";

export default function ErrorNote({ message, onRetry }: { message?: string; onRetry?: () => void }) {
  if (!message) return null;
  return (
    <div
      role="alert"
      className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-md border border-danger bg-danger/8 px-4 py-3"
    >
      <WarningCircle size={22} weight="fill" className="shrink-0 text-danger" aria-hidden />
      <p className="min-w-48 flex-1 font-medium">{message}</p>
      {onRetry && (
        <button className="btn" onClick={onRetry}>
          Réessayer
        </button>
      )}
    </div>
  );
}
