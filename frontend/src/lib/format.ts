const amount = new Intl.NumberFormat("fr-FR", { maximumFractionDigits: 2 });
const day = new Intl.DateTimeFormat("fr-FR", { day: "numeric", month: "short", year: "numeric" });
const dayAndTime = new Intl.DateTimeFormat("fr-FR", { dateStyle: "long", timeStyle: "short" });

export const count = (value: number) => amount.format(value);
export const money = (value: number, currency = "XOF") =>
  `${amount.format(value)} ${currency === "XOF" ? "FCFA" : currency}`;
export const date = (iso: string | null) => (iso ? day.format(new Date(iso)) : "Date inconnue");
export const dateTime = (iso: string | null) => (iso ? dayAndTime.format(new Date(iso)) : "Date inconnue");
/** Fin de l'identifiant : assez pour distinguer deux lignes, lisible à voix haute. */
export const shortId = (id: string) => `n° ${id.slice(-8)}`;
