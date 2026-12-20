"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, getMeta, pathPart, uniMap, type Meta, type MatchView } from "@/lib/api";

const KEYS = ["A", "B", "C", "D"];

export function Result() {
  const [view, setView] = useState<MatchView | null>(null);
  const [meta, setMeta] = useState<Meta | null>(null);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    const id = pathPart(1);
    getMeta().then(setMeta);
    api<MatchView>(`/match/${id}`).then(setView).catch((e) => setError((e as Error).message));
  }, []);

  if (error) {
    return (
      <div className="card waiting">
        <img src="/ink/spider.svg" alt="" />
        <h2>Couldn&apos;t find that result</h2>
        <Link className="btn btn-green" href="/#play">Play a game</Link>
      </div>
    );
  }
  if (!view || !meta) return <div className="card waiting"><p className="muted">Loading…</p></div>;
  if (view.status !== "done") {
    return (
      <div className="card waiting">
        <h2>This match isn&apos;t finished yet</h2>
        <Link className="btn btn-green" href={`/play?m=${view.id}`}>Back to the match</Link>
      </div>
    );
  }

  const unis = uniMap(meta.unis);
  const me = view.you!;
  const them = view.them;
  const short = (u?: string) => (u && unis[u]?.short) || u || "";
  const category = meta.categories.find((c) => c.id === view.category)?.label ?? view.category;
  const mine = view.seat >= 0;
  const changeFor = (u: string) => view.result?.changes?.find((c) => c.uni === u);
  const challengeURL = me.run_id && typeof window !== "undefined" ? `${window.location.origin}/c/${me.run_id}` : "";
  const shareText = `I scored ${me.score} for ${short(me.uni)} in ${category} on Rep Your Uni. Think your uni can beat that? `;

  let title = "Draw!";
  if (view.outcome === "win") title = mine ? `${short(me.uni)} takes it!` : `${short(me.uni)} won`;
  if (view.outcome === "loss") title = mine ? `${short(them?.uni)} got you this time` : `${short(them?.uni)} won`;
  if (view.outcome === "solo") title = `You scored ${me.score}`;

  async function copy() {
    try {
      await navigator.clipboard.writeText(challengeURL);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      /* clipboard blocked: the link is still visible */
    }
  }

  return (
    <main className="arena">
      <div className={`card verdict ${view.outcome === "win" ? "win" : view.outcome === "loss" ? "loss" : ""}`}>
        <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
          <span className="kicker">{category} · {view.mode === "ghost" ? "vs a recorded player" : view.mode === "friend" ? "friend challenge" : view.mode === "solo" ? "solo run" : view.mode === "room" ? "friend match" : "live match"}</span>
          <h1>{title}</h1>
          {them ? (
            <div className="scoreline" aria-label={`${me.score} to ${them.score}`}>
              {short(me.uni)} {me.score} <span className="muted" style={{ fontWeight: 500 }}>–</span> {them.score} {short(them.uni)}
            </div>
          ) : (
            <p className="muted">Nobody else was online, so this run is saved. The next player from another uni will face your answers.</p>
          )}
          {view.result?.counted ? (
            <div className="change">
              {[me.uni, them?.uni].filter(Boolean).map((u) => {
                const c = changeFor(u!);
                if (!c) return null;
                const d = Math.round(c.after - c.before);
                return (
                  <div key={u}>
                    {short(u)}: {Math.round(c.before)} → {Math.round(c.after)} ({d >= 0 ? "+" : ""}{d})
                  </div>
                );
              })}
            </div>
          ) : view.outcome !== "solo" ? (
            <p className="muted">Same uni, so the table doesn&apos;t change.</p>
          ) : null}
        </div>
        <img src={view.outcome === "loss" ? "/ink/thought.svg" : "/ink/trophy.svg"} alt="" />
      </div>

      {mine && (
        <div className="card pad" style={{ display: "flex", flexDirection: "column", gap: 12 }}>
          <h2 style={{ fontSize: 22 }}>Run it back</h2>
          <div className="actions">
            <Link className="btn btn-green" href="/#play">Play again</Link>
            {challengeURL && (
              <>
                <a className="btn btn-red" href={`https://wa.me/?text=${encodeURIComponent(shareText + challengeURL)}`} target="_blank" rel="noreferrer">
                  Challenge on WhatsApp
                </a>
                <button className="btn btn-line" type="button" onClick={copy}>{copied ? "Link copied" : "Copy challenge link"}</button>
              </>
            )}
          </div>
          {challengeURL && <p className="muted mono" style={{ fontSize: 13, overflowWrap: "anywhere" }}>{challengeURL}</p>}
        </div>
      )}

      <div className="card review">
        <div className="item"><h2 style={{ fontSize: 22 }}>The questions</h2></div>
        {view.review?.map((it, i) => (
          <div className="item" key={i}>
            <span className="q">{i + 1}. {it.text}</span>
            <span className="ans">
              <span className="ok">Answer: {KEYS[it.correct]}. {it.options[it.correct]}</span>
              {it.you && <Pick label={mine ? "You" : short(me.uni)} a={it.you} it={it} />}
              {it.them && <Pick label={short(them?.uni)} a={it.them} it={it} />}
            </span>
          </div>
        ))}
      </div>

      <p className="muted" style={{ textAlign: "center" }}>
        <Link href={`/u/${me.uni}`}>See {short(me.uni)}&apos;s record</Link>
        {them && them.uni !== me.uni && (
          <>
            {" · "}
            <Link href={`/vs/${me.uni}/${them.uni}`}>{short(me.uni)} vs {short(them.uni)} all time</Link>
          </>
        )}
      </p>
    </main>
  );
}

function Pick({ label, a, it }: { label: string; a: { choice: number; points: number; ms: number }; it: { options: string[]; correct: number } }) {
  const right = a.choice === it.correct;
  return (
    <span>
      {label}:{" "}
      <span className={right ? "ok" : "no"}>
        {a.choice < 0 ? "no answer" : `${KEYS[a.choice]}. ${it.options[a.choice]}`}
      </span>{" "}
      ({a.points} pts{a.choice >= 0 ? `, ${(a.ms / 1000).toFixed(1)}s` : ""})
    </span>
  );
}
