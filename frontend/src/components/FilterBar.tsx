interface FilterBarProps<T extends string> {
  label: string;
  all?: string;
  value: T | "";
  options: [value: T, label: string][];
  onChange: (value: T | "") => void;
}

export default function FilterBar<T extends string>({ label, all = "Toutes", value, options, onChange }: FilterBarProps<T>) {
  const choices: [T | "", string][] = [["", all], ...options];
  return (
    <div role="group" aria-label={label} className="flex flex-wrap gap-x-1 border-b border-line">
      {choices.map(([key, text]) => (
        <button
          key={key}
          aria-pressed={value === key}
          onClick={() => onChange(key)}
          className={`-mb-px min-h-11 border-b-3 px-3 font-medium ${
            value === key ? "border-ink" : "border-transparent text-ink-soft hover:text-ink"
          }`}
        >
          {text}
        </button>
      ))}
    </div>
  );
}
