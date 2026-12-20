// Types and calls for the Rep Your Uni API (served from the same address).

export type Uni = { id: string; short: string; name: string; state: string; kind: "federal" | "state" | "private" };
export type Category = { id: string; label: string };
export type Player = { id: string; uni: string; name: string };
export type Totals = { matches: number; online: number };
export type Meta = { unis: Uni[]; categories: Category[]; totals: Totals; per_match: number; seconds: number };

export type Ranking = { uni: string; rating: number; games: number; wins: number; draws: number; losses: number };
export type Rivalry = { x: string; y: string; x_wins: number; y_wins: number; draws: number; games: number };

export type Side = { uni: string; name: string; answered: number; score: number; finished: boolean; run_id?: number };
export type ReviewAnswer = { choice: number; points: number; ms: number };
export type ReviewItem = { text: string; options: string[]; correct: number; you?: ReviewAnswer; them?: ReviewAnswer };
export type RatingChange = { uni: string; before: number; after: number };
export type MatchView = {
  id: string;
  category: string;
  mode: "live" | "ghost" | "solo" | "friend";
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

// A uni appears in the main table after this many counted games.
export const RANKED_AFTER = 10;

// pathPart reads the n-th part of the address, e.g. /u/unilag -> pathPart(1) = "unilag".
export function pathPart(n: number): string {
  if (typeof window === "undefined") return "";
  return decodeURIComponent(window.location.pathname.split("/").filter(Boolean)[n] ?? "");
}
