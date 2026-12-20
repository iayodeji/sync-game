"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { RivalRow } from "@/components/rival-row";
import { api, getMeta, pathPart, RANKED_AFTER, uniMap, winPct, type Meta, type Ranking, type Rivalry, type Uni } from "@/lib/api";

type Data = { uni: Uni; ranking: Ranking; rivalries: Rivalry[] };

export function UniPage() {
  const [data, setData] = useState<Data | null>(null);
  const [meta, setMeta] = useState<Meta | null>(null);
  const [missing, setMissing] = useState(false);

  useEffect(() => {
    getMeta().then(setMeta);
    api<Data>(`/unis/${pathPart(1)}`).then(setData).catch(() => setMissing(true));
  }, []);

  if (missing) {
    return (
      <div className="card waiting">
        <img src="/ink/spider.svg" alt="" />
        <h2>No university at that address</h2>
        <Link className="btn btn-green" href="/#table">See the table</Link>
      </div>
    );
  }
  if (!data || !meta) return <div className="card waiting"><p className="muted">Loading…</p></div>;

  const { uni, ranking: r } = data;
  const unis = uniMap(meta.unis);
  return (
    <main className="arena">
      <div className="card verdict">
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <span className="kicker">{uni.kind} university · {uni.state}</span>
          <h1>{uni.short}</h1>
          <p className="muted">{uni.name}</p>
          <div className="pills" style={{ marginTop: 6 }}>
            <span className="pill">Rating <strong className="mono">{Math.round(r.rating)}</strong></span>
            <span className="pill">{r.games} game{r.games === 1 ? "" : "s"}</span>
            <span className="pill">{r.wins}W · {r.draws}D · {r.losses}L</span>
            {r.games > 0 && <span className="pill">{winPct(r)}% win</span>}
          </div>
          {r.games < RANKED_AFTER && (
            <p className="muted" style={{ fontSize: 14 }}>
              {RANKED_AFTER - r.games} more game{RANKED_AFTER - r.games === 1 ? "" : "s"} until {uni.short} is ranked.
            </p>
          )}
        </div>
        <img src="/ink/mortarboard.svg" alt="" />
      </div>
      <Link className="btn btn-green btn-big" href="/#play">Rep {uni.short}</Link>
      <div className="card rivals">
        <div className="pad" style={{ paddingBottom: 10 }}>
          <span className="kicker red">Head to head</span>
          <h2 style={{ fontSize: 24, marginTop: 4 }}>{uni.short} against everyone</h2>
        </div>
        {data.rivalries.length > 0 ? (
          data.rivalries.map((x) => <RivalRow key={x.y} r={x} unis={unis} />)
        ) : (
          <p className="muted pad" style={{ paddingTop: 0 }}>No games yet. Be the first to rep {uni.short}.</p>
        )}
      </div>
    </main>
  );
}
