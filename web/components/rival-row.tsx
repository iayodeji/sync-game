import Link from "next/link";
import type { Rivalry } from "@/lib/api";

// RivalRow is one head-to-head record with a tug-of-war bar, from X's side.
export function RivalRow({ r, unis }: { r: Rivalry; unis: Record<string, { short: string }> }) {
  const total = Math.max(r.games, 1);
  return (
    <Link className="rival" href={`/vs/${r.x}/${r.y}`}>
      <span className="l">{unis[r.x]?.short ?? r.x}</span>
      <span className="score" aria-label={`${r.x_wins} wins to ${r.y_wins}, ${r.draws} draws`}>
        {r.x_wins}–{r.y_wins}
      </span>
      <span className="r">{unis[r.y]?.short ?? r.y}</span>
      <span className="tug" style={{ gridColumn: "1 / -1" }} aria-hidden="true">
        <span className="a" style={{ width: `${(r.x_wins / total) * 100}%` }} />
        <span className="d" style={{ width: `${(r.draws / total) * 100}%` }} />
        <span className="b" style={{ width: `${(r.y_wins / total) * 100}%` }} />
      </span>
    </Link>
  );
}
