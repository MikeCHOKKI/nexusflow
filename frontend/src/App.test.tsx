import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import App from "./App";
import { alice, fakeServer, payment, phone, refusal, unpaidOrder } from "./test/server";

const TOKEN = "nexusflow_token";

async function open(page: string) {
  localStorage.setItem(TOKEN, "jeton");
  render(<App />);
  const nav = await screen.findByRole("navigation");
  await userEvent.click(within(nav).getByText(page));
}

describe("connexion", () => {
  it("demande de se connecter au lieu de montrer des chiffres", async () => {
    fakeServer();
    render(<App />);
    expect(await screen.findByLabelText("E-mail")).toBeTruthy();
    expect(screen.queryByRole("navigation")).toBeNull();
    expect(document.body.textContent).not.toContain("FCFA");
  });

  it("explique un mauvais mot de passe", async () => {
    fakeServer({ "POST /auth/login": refusal(401, "invalid email or password") });
    render(<App />);
    await userEvent.type(await screen.findByLabelText("E-mail"), "alice@example.com");
    await userEvent.type(screen.getByLabelText("Mot de passe"), "mauvais");
    await userEvent.click(screen.getByRole("button", { name: "Se connecter" }));
    expect((await screen.findByRole("alert")).textContent).toContain("incorrect");
    expect(localStorage.getItem(TOKEN)).toBeNull();
  });

  it("ouvre la session puis la ferme", async () => {
    const calls = fakeServer({ "POST /auth/login": [200, { token: "jeton", user: alice }] });
    render(<App />);
    await userEvent.type(await screen.findByLabelText("E-mail"), alice.email);
    await userEvent.type(screen.getByLabelText("Mot de passe"), "password123");
    await userEvent.click(screen.getByRole("button", { name: "Se connecter" }));
    expect(await screen.findByText("Alice Koné")).toBeTruthy();
    expect(calls[0]?.body).toEqual({ email: alice.email, password: "password123" });

    await userEvent.click(screen.getByRole("button", { name: "Se déconnecter" }));
    expect(await screen.findByLabelText("E-mail")).toBeTruthy();
    expect(localStorage.getItem(TOKEN)).toBeNull();
  });

  it("revient à la connexion quand la session a expiré", async () => {
    fakeServer({ "GET /auth/me": refusal(401, "invalid or expired token") });
    localStorage.setItem(TOKEN, "périmé");
    render(<App />);
    expect(await screen.findByLabelText("E-mail")).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toContain("expiré");
  });

  it("garde la session quand le serveur est en panne", async () => {
    fakeServer({ "GET /auth/me": refusal(503, "service unavailable, try again later") });
    localStorage.setItem(TOKEN, "jeton");
    render(<App />);
    expect(await screen.findByRole("button", { name: "Réessayer" })).toBeTruthy();
    expect(localStorage.getItem(TOKEN)).toBe("jeton");
  });

  it("cache à un client les pages réservées à l'administrateur", async () => {
    fakeServer({ "GET /auth/me": [200, alice] });
    await open("Produits");
    expect(await screen.findByText("Smartphone Pro X")).toBeTruthy();
    expect(screen.queryByText("Utilisateurs")).toBeNull();
    expect(screen.queryByText("Tableau de bord")).toBeNull();
    expect(screen.queryByRole("button", { name: /Supprimer/ })).toBeNull();
  });
});

describe("tableau de bord", () => {
  it("n'invente aucun chiffre quand le serveur ne répond pas", async () => {
    fakeServer({ "GET /dashboard/stats": refusal(503, "service unavailable, try again later") });
    localStorage.setItem(TOKEN, "jeton");
    render(<App />);
    expect((await screen.findByRole("alert")).textContent).toContain("ne répond pas");
    expect(document.body.textContent).not.toMatch(/99,9|99\.9|FCFA/);
  });

  it("dit qu'un chiffre est indisponible au lieu d'afficher zéro", async () => {
    fakeServer({ "GET /dashboard/stats": [200, {
      totalProducts: 5, totalOrders: 2, totalRevenue: null, totalUsers: 3,
      ordersTrend: [], recentOrders: [], services: [
        { name: "api-gateway", status: "degraded", latencyMs: 3, missing: ["redis"] },
        { name: "service-payment", status: "down", latencyMs: 3000, missing: [] },
        { name: "service-notify", status: "down", latencyMs: 900, missing: ["redis", "smtp"] },
      ],
    }] });
    localStorage.setItem(TOKEN, "jeton");
    render(<App />);
    expect(await screen.findByText("Indisponible")).toBeTruthy();
    const states = screen.getAllByRole("listitem").map((item) => item.textContent);
    expect(states).toEqual([
      "api-gatewayFonctionne sans Redis",
      "service-paymentNe répond pas",
      "service-notifyEn panne : Redis et serveur d'e-mails injoignables",
    ]);
  });
});

describe("commandes", () => {
  it("ne prête aucun moyen de paiement à une commande impayée", async () => {
    fakeServer();
    await open("Commandes");
    expect(await screen.findByText("Alice Koné")).toBeTruthy();
    expect(screen.getByText("Non payée")).toBeTruthy();
    expect(screen.queryByText("Wave")).toBeNull();
  });

  it("ne dit plus payée une commande remboursée", async () => {
    const refunded = { ...unpaidOrder, status: "refunded", payment_id: payment.id };
    fakeServer({ "GET /orders": [200, { orders: [refunded], pagination: { total: 1 } }] });
    await open("Commandes");
    expect(await screen.findByText("Argent rendu")).toBeTruthy();
    expect(screen.queryByText("Payée")).toBeNull();
  });

  it("garde l'ancien statut quand le serveur refuse le nouveau", async () => {
    fakeServer({ [`PUT /orders/${unpaidOrder.id}/status`]: refusal(409, "Commande déjà close (cancelled)") });
    await open("Commandes");
    await userEvent.click(await screen.findByRole("button", { name: /Ouvrir la commande/ }));
    const dialog = screen.getByRole("dialog");
    await userEvent.click(within(dialog).getByRole("button", { name: "Expédiée" }));
    expect((await within(dialog).findByRole("alert")).textContent).toContain("déjà close");
    expect(within(dialog).getAllByText("En attente").length).toBeGreaterThan(0);
  });
});

describe("paiements", () => {
  it("affiche des mots, pas les numéros de l'API", async () => {
    fakeServer();
    await open("Paiements");
    expect(await screen.findByText("Orange Money")).toBeTruthy();
    expect(within(screen.getByRole("table")).getByText("Payé")).toBeTruthy();
  });

  it("ne montre pas comme remboursé un paiement que le serveur a refusé de rendre", async () => {
    fakeServer({ [`POST /payments/${payment.id}/refund`]: refusal(409, "only a completed payment can be refunded") });
    await open("Paiements");
    await userEvent.click(await screen.findByRole("button", { name: /Rembourser/ }));
    const dialog = screen.getByRole("dialog");
    await userEvent.click(within(dialog).getByRole("button", { name: /Rembourser/ }));
    expect((await within(dialog).findByRole("alert")).textContent).toContain("Seul un paiement accepté");
    expect(within(screen.getByRole("table")).queryByText("Remboursé")).toBeNull();
  });
});

describe("produits", () => {
  it("garde à l'écran un produit que le serveur n'a pas supprimé", async () => {
    fakeServer({ [`DELETE /products/${phone.id}`]: refusal(503, "service unavailable, try again later") });
    await open("Produits");
    await userEvent.click(await screen.findByRole("button", { name: /Supprimer Smartphone/ }));
    const dialog = screen.getByRole("dialog");
    await userEvent.click(within(dialog).getByRole("button", { name: "Supprimer" }));
    expect((await within(dialog).findByRole("alert")).textContent).toContain("ne répond pas");
    expect(within(screen.getByRole("table")).getByText("Smartphone Pro X")).toBeTruthy();
  });

  it("filtre par catégorie et par nom sur le serveur", async () => {
    const calls = fakeServer();
    await open("Produits");
    await userEvent.selectOptions(await screen.findByLabelText("Catégorie"), "Audio");
    await userEvent.type(screen.getByLabelText("Rechercher un produit"), "casque");
    await waitFor(() => {
      const last = new URLSearchParams(calls[calls.length - 1]?.url.split("?")[1]);
      expect([last.get("category"), last.get("search")]).toEqual(["Audio", "casque"]);
    });
  });
});
