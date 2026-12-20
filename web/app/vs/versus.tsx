"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, pathPart, type Ranking, type Rivalry, type Uni } from "@/lib/api";

type Data = { x: Uni; y: Uni; record: Rivalry; ratings: [Ranking, Ranking] };

export function Versus() {
  const [data, setData] = useState<Data | null>(null);
  const [missing, setMissing] = useState(false);

  useEffect(() => {
    api<Data>(`/vs/${pathPart(1)}/${pathPart(2)}`).then(setData).catch(() => setMissing(true));
  }, []);

  if (missing) {
    return (
      <div className="card waiting">
        <img src="/ink/spider.svg" alt="" />
        <h2>Pick two different universities</h2>
        <Link className="btn btn-green" href="/#rivalries">See the rivalries</Link>
      </div>
    );
  }
  if (!data) return <div className="card waiting"><p className="muted">Loading…</p></div>;

  const { x, y, record: r, ratings } = data;
  const total = Math.max(r.games, 1);
  const leader = r.x_wins === r.y_wins ? null : r.x_wins > r.y_wins ? x : y;
  const lead = Math.round((Math.max(r.x_wins, r.y_wins) / total) * 100);

  return (
    <main className="arena">
      <div className="card pad" style={{ display: "flex", flexDirection: "column", gap: 18, alignItems: "stretch" }}>
        <span className="kicker red" style={{ textAlign: "center" }}>The beef</span>
        <div className="versus" style={{ padding: 0 }}>
          <div className="player">
            <Link className="uni" href={`/u/${x.id}`} style={{ textDecoration: "none", color: "inherit" }}>{x.short}</Link>
            <div className="who">{x.name}</div>
            <div className="pts">Rating {Math.round(ratings[0].rating)}</div>
          </div>
          <img src="/ink/clash.svg" alt="" style={{ width: 120, height: "auto" }} />
          <div className="player right">
            <Link className="uni" href={`/u/${y.id}`} style={{ textDecoration: "none", color: "inherit" }}>{y.short}</Link>
            <div className="who">{y.name}</div>
            <div className="pts">Rating {Math.round(ratings[1].rating)}</div>
          </div>
        </div>
        <div className="scoreline" style={{ textAlign: "center" }} aria-label={`${x.short} ${r.x_wins} wins, ${y.short} ${r.y_wins} wins, ${r.draws} draws`}>
          {r.x_wins} <span className="muted" style={{ fontWeight: 500 }}>–</span> {r.y_wins}
        </div>
        <div className="tug" aria-hidden="true">
          <span className="a" style={{ width: `${(r.x_wins / total) * 100}%` }} />
          <span className="d" style={{ width: `${(r.draws / total) * 100}%` }} />
          <span className="b" style={{ width: `${(r.y_wins / total) * 100}%` }} />
        </div>
        <p className="muted" style={{ textAlign: "center" }}>
          {r.games === 0
            ? `${x.short} and ${y.short} haven't met yet. Start the beef.`
            : leader
              ? `${leader.short} leads after ${r.games} game${r.games === 1 ? "" : "s"}, winning ${lead}%. ${r.draws ? `${r.draws} draw${r.draws === 1 ? "" : "s"}.` : ""}`
              : `Dead level after ${r.games} game${r.games === 1 ? "" : "s"}.`}
        </p>
        <div className="actions" style={{ justifyContent: "center" }}>
          <Link className="btn btn-green" href="/#play">Rep your side</Link>
        </div>
      </div>
    </main>
  );
}
