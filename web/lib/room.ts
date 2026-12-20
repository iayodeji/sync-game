// Shapes returned by the API's /api/rooms/{code} and its event stream.
export type Result = {
  round: number;
  kind: "readme" | "snap";
  question?: string;
  answers?: [string, string];
  guesses?: [string, string];
  in_sync?: boolean;
  points: [number, number];
  ms?: [number, number];
  winner: number;
  note?: string;
};

export type PlayerView = { name: string; score: number; status: string; done: boolean };

export type RoomView = {
  code: string;
  deck: string;
  phase: "waiting" | "readme" | "snap_ready" | "snap_go" | "reveal" | "finished";
  round: number;
  total: number;
  snap_next: boolean;
  players: PlayerView[];
  question?: string;
  history: Result[];
  latency_ms: number;
  ended_by?: string;
  updated_at: string;
};
