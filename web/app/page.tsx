"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Footer, Header } from "@/components/header";
import { InviteCard } from "@/components/invite-card";
import { RivalRow } from "@/components/rival-row";
import { UniPicker } from "@/components/uni-picker";
import { api, getMe, getMeta, rememberRef, savePlayer, uniMap, winPct, type Meta, type Player, type Ranking, type Rivalry } from "@/lib/api";
import { officialSource, officialTop10 } from "@/lib/official";

export default function Home() {
  const router = useRouter();
  const [meta, setMeta] = useState<Meta | null>(null);
  const [me, setMe] = useState<Player | null>(null);
  const [uni, setUni] = useState("");
  const [name, setName] = useState("");
  const [category, setCategory] = useState("mixed");
  const [busy, setBusy] = useState<"" | "rival" | "friend">("");
  const [error, setError] = useState("");
  const [board, setBoard] = useState<{ rankings: Ranking[]; rivalries: Rivalry[] } | null>(null);

  useEffect(() => {
    rememberRef(new URLSearchParams(window.location.search).get("ref"));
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

  async function start(kind: "rival" | "friend") {
    if (!uni) {
      setError("Pick your university first.");
      return;
    }
    setBusy(kind);
    setError("");
    try {
      if (!me || me.uni !== uni || me.name !== name.trim()) setMe(await savePlayer(uni, name));
      const { match } = await api<{ match: string }>(kind === "rival" ? "/play" : "/rooms", { body: { category } });
      router.push(`/play?m=${match}`);
    } catch (e) {
      setError((e as Error).message);
      setBusy("");
    }
  }

  const rankings = board?.rankings ?? [];
  const short = meta && uni ? unis[uni]?.short : "";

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
                Pick your school and face a student from another uni: five questions, 30 seconds each. Win, and your
                university climbs the table. Lose, and your rivals do.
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
                  <button className="btn btn-green btn-big btn-wide" type="button" onClick={() => start("rival")} disabled={!!busy}>
                    {busy === "rival" ? "Finding a rival…" : short ? `Rep ${short}: find a rival` : "Find a rival"}
                  </button>
                  <button className="btn btn-line btn-wide" type="button" onClick={() => start("friend")} disabled={!!busy}>
                    {busy === "friend" ? "Opening a room…" : "Play a friend"}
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
            {me && meta && <InviteCard me={me} unis={unis} players={rankings.find((r) => r.uni === me.uni)?.players} />}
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
              {rankings.length > 0 ? (
                <table className="rank">
                  <thead>
                    <tr>
                      <th scope="col">#</th>
                      <th scope="col">University</th>
                      <th scope="col" className="num">Rating</th>
                      <th scope="col" className="num hide-sm">Games</th>
                      <th scope="col" className="num">Squad</th>
                      <th scope="col" className="num hide-sm">Win %</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rankings.map((r, i) => (
                      <tr key={r.uni} className={r.uni === me?.uni ? "me" : undefined}>
                        <td className="pos">{i + 1}</td>
                        <td className="uni-cell">
                          <Link href={`/u/${r.uni}`}>
                            {unis[r.uni]?.short ?? r.uni}
                            <small>{unis[r.uni]?.name}</small>
                          </Link>
                        </td>
                        <td className="num">{Math.round(r.rating)}</td>
                        <td className="num hide-sm">{r.games}</td>
                        <td className="num">{r.players}</td>
                        <td className="num hide-sm">{winPct(r)}%</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              ) : (
                <div className="empty">
                  <img src="/ink/trophy.svg" alt="" />
                  <p className="muted">No games yet. Win the first one and your uni takes the top spot.</p>
                </div>
              )}
            </div>
            <aside className="side card">
              <div className="pad" style={{ paddingBottom: 8 }}>
                <span className="kicker red">Official</span>
                <h3 style={{ fontSize: 20, marginTop: 4 }}>2026 FG ranking: top 10</h3>
                <p className="muted" style={{ fontSize: 13, marginTop: 4 }}>
                  The Federal Government&apos;s national university ranking. Does the quiz agree?
                </p>
              </div>
              <table className="rank">
                <thead>
                  <tr>
                    <th scope="col">#</th>
                    <th scope="col">University</th>
                    <th scope="col" className="num">Score</th>
                  </tr>
                </thead>
                <tbody>
                  {officialTop10.map((o, i) => (
                    <tr key={o.uni} className={o.uni === me?.uni ? "me" : undefined}>
                      <td className="pos">{i + 1}</td>
                      <td className="uni-cell">
                        <Link href={`/u/${o.uni}`}>{unis[o.uni]?.short ?? o.uni}</Link>
                      </td>
                      <td className="num">{o.points.toFixed(2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <p className="muted pad" style={{ fontSize: 12 }}>
                Source: <a href={officialSource.url} target="_blank" rel="noreferrer">{officialSource.label}</a>
              </p>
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
