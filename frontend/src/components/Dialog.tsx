import { X } from "@phosphor-icons/react";
import { useEffect, useRef, type ReactNode } from "react";

interface DialogProps {
  title: string;
  onClose: () => void;
  width?: string;
  children: ReactNode;
}

/** La balise <dialog> garde le clavier dans la fenêtre et gère Échap toute seule. */
export default function Dialog({ title, onClose, width, children }: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);

  return (
    <dialog
      ref={ref}
      aria-label={title}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onClick={(e) => e.target === ref.current && onClose()}
      style={width ? ({ "--dialog-width": width } as React.CSSProperties) : undefined}
    >
      <div className="flex items-center justify-between gap-4 border-b border-line py-2 pl-6 pr-3">
        <h2 className="text-xl">{title}</h2>
        <button className="btn btn-icon" onClick={onClose} aria-label="Fermer">
          <X size={20} />
        </button>
      </div>
      <div className="grid gap-5 p-6">{children}</div>
    </dialog>
  );
}
