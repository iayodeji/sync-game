// Types and calls for the Rep Your Uni API (served from the same address).

export type Uni = { id: string; short: string; name: string; state: string; kind: "federal" | "state" | "private" };
export type Category = { id: string; label: string };
export type Player = { code: string; uni: string; name: string; recruits: number };
export type Totals = { matches: number; online: number };
export type Meta = { unis: Uni[]; categories: Category[]; totals: Totals; per_match: number; seconds: number };

export type Ranking = { uni: string; players: number; rating: number; games: number; wins: number; draws: number; losses: number };
export type Rivalry = { x: string; y: string; x_wins: number; y_wins: number; draws: number; games: number };

export type Side = { uni: string; name: string; answered: number; score: number; finished: boolean; run_id?: number };
export type ReviewAnswer = { choice: number; points: number; ms: number };
export type ReviewItem = { text: string; options: string[]; correct: number; you?: ReviewAnswer; them?: ReviewAnswer };
export type RatingChange = { uni: string; before: number; after: number };
export type MatchView = {
  id: string;
  category: string;
  mode: "live" | "ghost" | "solo" | "friend" | "room";
  status: "waiting" | "playing" | "done" | "expired";
  total: number;
  seat: number;
  you?: Side;
  them?: Side;
  result?: { winner: number; counted: boolean; changes?: RatingChange[]; note?: string; scores: [number, number]; unis: [string, string] };
  outcome?: "win" | "loss" | "draw" | "solo";
  review?: ReviewItem[];
};
export type Shown = { index: number; category: string; text: string; options: string[] };
export type AnswerResult = { correct: number; points: number; score: number; late: boolean; done: boolean };

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

export async function api<T>(path: string, init?: { method?: string; body?: unknown }): Promise<T> {
  const res = await fetch(`/api${path}`, {
    method: init?.method ?? (init?.body !== undefined ? "POST" : "GET"),
    headers: init?.body !== undefined ? { "Content-Type": "application/json" } : undefined,
    body: init?.body !== undefined ? JSON.stringify(init.body) : undefined,
    credentials: "same-origin",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new ApiError(res.status, (data as { error?: string }).error ?? "Something went wrong");
  return data as T;
}

let metaPromise: Promise<Meta> | null = null;
export function getMeta(): Promise<Meta> {
  metaPromise ??= api<Meta>("/meta");
  return metaPromise;
}

export async function getMe(): Promise<Player | null> {
  try {
    return await api<Player>("/me");
  } catch {
    return null;
  }
}

export function uniMap(unis: Uni[]): Record<string, Uni> {
  return Object.fromEntries(unis.map((u) => [u.id, u]));
}

export function winPct(r: { wins: number; draws: number; games: number }): number {
  return r.games ? Math.round(((r.wins + r.draws / 2) / r.games) * 100) : 0;
}

// Invite codes: a link like /?ref=CODE credits whoever shared it when a new
// player joins. Kept until the visitor has picked their uni.
export function rememberRef(code: string | null) {
  if (code && /^[a-z0-9]{4,12}$/.test(code)) localStorage.setItem("ryu_ref", code);
}
export function savedRef(): string {
  return (typeof window !== "undefined" && localStorage.getItem("ryu_ref")) || "";
}

export function inviteURL(code: string): string {
  return `${window.location.origin}/?ref=${code}`;
}

export function whatsapp(text: string): string {
  return `https://wa.me/?text=${encodeURIComponent(text)}`;
}

// savePlayer creates or updates the player, passing any remembered invite code.
export async function savePlayer(uni: string, name: string, ref?: string): Promise<Player> {
  const p = await api<Player>("/me", { body: { uni, name, ref: ref || savedRef() } });
  localStorage.removeItem("ryu_ref");
  return p;
}

// pathPart reads the n-th part of the address, e.g. /u/unilag -> pathPart(1) = "unilag".
export function pathPart(n: number): string {
  if (typeof window === "undefined") return "";
  return decodeURIComponent(window.location.pathname.split("/").filter(Boolean)[n] ?? "");
}
