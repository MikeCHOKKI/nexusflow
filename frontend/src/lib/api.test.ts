import { describe, expect, it, vi } from "vitest";
import { fakeServer } from "../test/server";
import { orders, payments, products, toDate } from "./api";

describe("conversion des réponses de l'API", () => {
  it("lit les dates des trois langages", () => {
    const expected = "2026-12-29T10:05:00.000Z";
    for (const value of ["2026-12-29 10:05:00.123456+00", "2026-12-29T10:05:00.123456+00:00", "2026-12-29T10:05:00Z"]) {
      expect(toDate(value)).toBe(expected);
    }
    expect(toDate(undefined)).toBeNull();
  });

  it("comprend qu'un champ absent vaut zéro ou faux", async () => {
    fakeServer({ "GET /products": [200, { products: [{ id: "p1", name: "Épuisé", price: 10 }], pagination: { total: 1 } }] });
    const page = await products.list({ page: 1, search: "", category: "" });
    expect(page.items[0]).toMatchObject({ stock: 0, isActive: false });
  });

  it("accepte une liste vide, que l'API envoie sans liste ni total", async () => {
    fakeServer({ "GET /payments": [200, { pagination: { page: 1, limit: 20 } }] });
    expect(await payments.list({ page: 1, status: "" })).toEqual({ items: [], total: 0, totalPages: 0 });
  });

  it("envoie le nom de statut que la passerelle attend", async () => {
    const calls = fakeServer();
    await payments.list({ page: 2, status: "completed" });
    expect(calls[0]?.url).toBe("/payments?page=2&status=PAYMENT_COMPLETED&limit=20");
  });

  it("explique une panne même quand la réponse n'est pas du JSON", async () => {
    fakeServer({ "GET /orders": [502, undefined] });
    await expect(orders.list({ page: 1, status: "" })).rejects.toThrow("ne répond pas");
  });

  it("donne la référence à chercher dans les journaux, pour une panne seulement", async () => {
    fakeServer({ "GET /orders": [503, { message: "x" }], "GET /payments": [409, { message: "déjà close" }] });
    await expect(orders.list({ page: 1, status: "" })).rejects.toThrow("Référence : 5f3a9c0be1d2f467");
    await expect(payments.list({ page: 1, status: "" })).rejects.not.toThrow("Référence");
  });

  it("cesse d'attendre un serveur qui ne répond jamais", async () => {
    vi.useFakeTimers();
    try {
      vi.stubGlobal("fetch", (_: string, { signal }: RequestInit) =>
        new Promise((_resolve, reject) => signal?.addEventListener("abort", () => reject(signal.reason))));
      const answer = expect(orders.list({ page: 1, status: "" })).rejects.toThrow("met trop de temps");
      await vi.advanceTimersByTimeAsync(15_000);
      await answer;
    } finally {
      vi.useRealTimers();
    }
  });
});
