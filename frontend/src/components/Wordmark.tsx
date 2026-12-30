export default function Wordmark({ large = false }: { large?: boolean }) {
  return (
    <span className={`flex items-center font-display font-bold tracking-tight ${large ? "gap-3 text-3xl" : "gap-2.5 text-xl"}`}>
      <svg viewBox="7 6 18 20" className={large ? "h-8" : "h-5"} aria-hidden>
        <path d="M8 24V8l16 16V8" fill="none" stroke="var(--color-accent)" strokeWidth="4" strokeLinejoin="bevel" />
      </svg>
      NexusFlow
    </span>
  );
}
