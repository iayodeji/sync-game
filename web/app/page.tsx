"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Footer, Header } from "@/components/header";
import { RivalRow } from "@/components/rival-row";
import { UniPicker } from "@/components/uni-picker";
import { api, getMe, getMeta, RANKED_AFTER, uniMap, winPct, type Meta, type Player, type Ranking, type Rivalry } from "@/lib/api";

export default function Home() {
  const router = useRouter();
  const [meta, setMeta] = useState<Meta | null>(null);
  const [me, setMe] = useState<Player | null>(null);
  const [uni, setUni] = useState("");
  const [name, setName] = useState("");
  const [category, setCategory] = useState("mixed");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [board, setBoard] = useState<{ rankings: Ranking[]; rivalries: Rivalry[] } | null>(null);

  useEffect(() => {
    getMeta().then(setMeta).catch(() => setError("Couldn't reach the server. Refresh to try again."));
    getMe().then((p) => {
      if (p) {
        setMe(p);
        setUni(p.uni);
        setName(p.name);
      }
    });
    api<{ rankings: Ranking[]; rivalries: Rivalry[] }>("/rankings").then(setBoard).catch(() => {});
  }, []);

  const unis = meta ? uniMap(meta.unis) : {};

  async function play() {
    if (!uni) {
      setError("Pick your university first.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (!me || me.uni !== uni || me.name !== name.trim()) {
        setMe(await api<Player>("/me", { body: { uni, name } }));
      }
      const { match } = await api<{ match: string }>("/play", { body: { category } });
      router.push(`/play?m=${match}`);
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  }

  const ranked = (board?.rankings ?? []).filter((r) => r.games >= RANKED_AFTER);
  const rising = (board?.rankings ?? []).filter((r) => r.games < RANKED_AFTER);

  return (
    <div className="wrap">
      <Header />
      <main>
        <section className="hero" id="play">
          <div className="hero-col">
            <div className="hero-text">
              <span className="kicker">Nigeria&apos;s university quiz war</span>
              <div className="hero-art sm" aria-hidden="true">
                <img className="clash" src="/ink/clash.svg" alt="" />
              </div>
              <h1>
                Which uni get <em>sense</em> pass? Settle it.
              </h1>
              <p className="lede">
                Pick your school. You&apos;re matched with a student from another uni for five quick questions. Win, and
                your university climbs the table. Lose, and your rivals do.
              </p>
            </div>
            <div className="card join">
              {meta ? (
                <>
                  <div className="row">
                    <UniPicker unis={meta.unis} value={uni} onChange={setUni} />
                    <label className="field" htmlFor="name">
                      Your name (optional)
                      <input id="name" value={name} maxLength={20} onChange={(e) => setName(e.target.value)} placeholder="e.g. Tolu" autoComplete="nickname" />
                    </label>
                  </div>
                  <div>
                    <span className="field" id="cat-label" style={{ marginBottom: 8 }}>Category</span>
                    <div className="chips" role="group" aria-labelledby="cat-label">
                      {meta.categories.map((c) => (
                        <button key={c.id} type="button" className="chip" aria-pressed={category === c.id} onClick={() => setCategory(c.id)}>
                          {c.label}
                        </button>
                      ))}
                    </div>
                  </div>
                  <button className="btn btn-green btn-big btn-wide" type="button" onClick={play} disabled={busy}>
                    {busy ? "Finding a rival…" : uni && unis[uni] ? `Rep ${unis[uni].short}: find a rival` : "Find a rival"}
                  </button>
                  {error && <p className="error" role="alert">{error}</p>}
                  <div className="stats-line">
                    <span><span className="dot live" aria-hidden="true" /> {meta.totals.online} playing now</span>
                    <span>{meta.totals.matches.toLocaleString()} uni-vs-uni game{meta.totals.matches === 1 ? "" : "s"} played</span>
                  </div>
                </>
              ) : (
                <p className="muted">{error || "Loading…"}</p>
              )}
            </div>
          </div>
          <div className="hero-art lg" aria-hidden="true">
            <img className="clash" src="/ink/clash.svg" alt="" />
            <img className="cap" src="/ink/mortarboard.svg" alt="" />
          </div>
        </section>

        <section className="section" id="table">
          <span className="kicker">The table</span>
          <h2>Who&apos;s on top right now</h2>
          <div className="two">
            <div className="main card table-wrap">
              {ranked.length > 0 ? (
                <RankTable rows={ranked} unis={unis} mine={me?.uni} start={1} />
              ) : (
                <div className="empty">
                  <img src="/ink/trophy.svg" alt="" />
                  <p className="muted">No uni has played {RANKED_AFTER} games yet. The first to get there takes the top spot.</p>
                </div>
              )}
            </div>
            <aside className="side card">
              <div className="pad" style={{ paddingBottom: 8 }}>
                <span className="kicker red">Coming up</span>
                <h3 style={{ fontSize: 20, marginTop: 4 }}>Not ranked yet</h3>
                <p className="muted" style={{ fontSize: 14, marginTop: 4 }}>Ranked after {RANKED_AFTER} games.</p>
              </div>
              {rising.length > 0 ? (
                <RankTable rows={rising.slice(0, 12)} unis={unis} mine={me?.uni} compact />
              ) : (
                <p className="muted pad" style={{ paddingTop: 0 }}>Every uni is waiting for its first game.</p>
              )}
            </aside>
          </div>
        </section>

        <section className="section" id="rivalries">
          <span className="kicker red">Rivalries</span>
          <h2>The beef, by the numbers</h2>
          <div className="card rivals" style={{ marginTop: 20 }}>
            {board && board.rivalries.length > 0 ? (
              board.rivalries.map((r) => <RivalRow key={r.x + r.y} r={r} unis={unis} />)
            ) : (
              <div className="empty">
                <img src="/ink/clash.svg" alt="" />
                <p className="muted">No rivalries yet. Play a game and start one.</p>
              </div>
            )}
          </div>
        </section>
      </main>
      <Footer />
    </div>
  );
}

function RankTable({ rows, unis, mine, start, compact }: { rows: Ranking[]; unis: Record<string, { short: string; name: string }>; mine?: string; start?: number; compact?: boolean }) {
  return (
    <table className="rank">
      <thead>
        <tr>
          {start && <th scope="col">#</th>}
          <th scope="col">University</th>
          <th scope="col" className="num">Rating</th>
          {!compact && <th scope="col" className="num hide-sm">Games</th>}
          <th scope="col" className="num">Win %</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((r, i) => (
          <tr key={r.uni} className={r.uni === mine ? "me" : undefined}>
            {start && <td className="pos">{start + i}</td>}
            <td className="uni-cell">
              <Link href={`/u/${r.uni}`}>
                {unis[r.uni]?.short ?? r.uni}
                {!compact && <small>{unis[r.uni]?.name}</small>}
              </Link>
            </td>
            <td className="num">{Math.round(r.rating)}</td>
            {!compact && <td className="num hide-sm">{r.games}</td>}
            <td className="num">{winPct(r)}%</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
