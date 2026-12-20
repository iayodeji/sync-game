"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError, getMeta, uniMap, whatsapp, type AnswerResult, type MatchView, type Shown, type Uni } from "@/lib/api";

const FALLBACK_AFTER_MS = 8000;
const FEEDBACK_MS = 1100;
const KEYS = ["A", "B", "C", "D"];

type Phase = "loading" | "waiting" | "asking" | "feedback" | "finishing" | "expired" | "error";

export function Arena() {
  const router = useRouter();
  const [id, setId] = useState("");
  const [unis, setUnis] = useState<Record<string, Uni>>({});
  const [view, setView] = useState<MatchView | null>(null);
  const [phase, setPhase] = useState<Phase>("loading");
  const [q, setQ] = useState<Shown | null>(null);
  const [left, setLeft] = useState(0);
  const [total, setTotal] = useState(10000);
  const [picked, setPicked] = useState<number | null>(null);
  const [result, setResult] = useState<AnswerResult | null>(null);
  const [error, setError] = useState("");
  const deadline = useRef(0);
  const asking = useRef(false);
  const fellBack = useRef(false);

  // Match ID from ?m=…
  useEffect(() => {
    const m = new URLSearchParams(window.location.search).get("m") ?? "";
    if (!m) router.replace("/");
    setId(m);
    getMeta().then((meta) => setUnis(uniMap(meta.unis)));
  }, [router]);

  // Live view of the match.
  useEffect(() => {
    if (!id) return;
    const es = new EventSource(`/api/match/${id}/events`);
    es.addEventListener("match", (e) => setView(JSON.parse((e as MessageEvent).data)));
    es.onerror = () => {
      // The stream closes itself when the match ends; fetch once to be sure.
      api<MatchView>(`/match/${id}`).then(setView).catch(() => {});
    };
    return () => es.close();
  }, [id]);

  const next = useCallback(async () => {
    if (asking.current) return;
    asking.current = true;
    try {
      const r = await api<{ question: Shown; ms_left: number; ms_total: number }>(`/match/${id}/next`, { body: {} });
      deadline.current = Date.now() + r.ms_left;
      setTotal(r.ms_total);
      setLeft(r.ms_left);
      setQ(r.question);
      setPicked(null);
      setResult(null);
      setPhase("asking");
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) setPhase("finishing");
      else {
        setError((e as Error).message);
        setPhase("error");
      }
    } finally {
      asking.current = false;
    }
  }, [id]);

  // React to the match's state.
  useEffect(() => {
    if (!view) return;
    if (view.status === "done") {
      router.replace(`/m/${view.id}`);
      return;
    }
    if (view.status === "expired") {
      setPhase("expired");
      return;
    }
    if (view.status === "waiting") {
      setPhase("waiting");
      if (!fellBack.current && view.mode !== "room") {
        const t = setTimeout(() => {
          fellBack.current = true;
          api<MatchView>(`/match/${view.id}/fallback`, { body: {} }).then(setView).catch(() => {});
        }, FALLBACK_AFTER_MS);
        return () => clearTimeout(t);
      }
      return;
    }
    if (view.status === "playing" && view.you) {
      if (view.you.finished) setPhase("finishing");
      else if (phase === "loading" || phase === "waiting") next();
    }
  }, [view, phase, next, router]);

  const answer = useCallback(
    async (choice: number) => {
      if (!q || picked !== null) return;
      setPicked(choice);
      try {
        const r = await api<AnswerResult>(`/match/${id}/answer`, { body: { index: q.index, choice } });
        setResult(r);
        setPhase("feedback");
        setTimeout(() => {
          if (r.done) setPhase("finishing");
          else next();
        }, FEEDBACK_MS);
      } catch (e) {
        setError((e as Error).message);
        setPhase("error");
      }
    },
    [id, q, picked, next],
  );

  // Countdown; time running out sends "no answer".
  useEffect(() => {
    if (phase !== "asking") return;
    const t = setInterval(() => {
      const l = Math.max(0, deadline.current - Date.now());
      setLeft(l);
      if (l === 0) {
        clearInterval(t);
        answer(-1);
      }
    }, 100);
    return () => clearInterval(t);
  }, [phase, answer]);

  const you = view?.you;
  const them = view?.them;
  const name = (u?: string) => (u && unis[u]?.short) || u || "…";

  if (phase === "expired") {
    return (
      <div className="card waiting">
        <img src="/ink/spider.svg" alt="" />
        <h2>That match timed out</h2>
        <Link className="btn btn-green" href="/#play">Find a new rival</Link>
      </div>
    );
  }
  if (phase === "error") {
    return (
      <div className="card waiting">
        <img src="/ink/thought.svg" alt="" />
        <h2>Something went wrong</h2>
        <p className="muted">{error}</p>
        <Link className="btn btn-green" href="/#play">Back to the start</Link>
      </div>
    );
  }

  return (
    <main className="arena">
      <div className="card versus" aria-live="polite">
        <Side label={name(you?.uni)} who={you?.name ? you.name : "You"} side={you} total={view?.total ?? 5} />
        <span className="vs">vs</span>
        <Side
          right
          label={them ? name(them.uni) : view?.mode === "solo" ? "—" : "?"}
          who={them ? them.name || (view?.mode === "ghost" ? "Earlier player" : view?.mode === "friend" ? "Your challenger" : view?.mode === "room" ? "Your friend" : "Rival") : view?.mode === "solo" ? "No rival online" : view?.mode === "room" ? "Waiting for friend…" : "Searching…"}
          side={them}
          total={view?.total ?? 5}
        />
      </div>

      {phase === "loading" && <div className="card waiting"><p className="muted">Loading the match…</p></div>}

      {phase === "waiting" && view?.mode === "room" && <RoomWaiting id={view.id} short={name(you?.uni)} />}

      {phase === "waiting" && view?.mode !== "room" && (
        <div className="card waiting">
          <img className="bob" src="/ink/clash.svg" alt="" />
          <h2>Finding a rival from another uni…</h2>
          <p className="muted">If nobody&apos;s online, you&apos;ll face the recorded answers of a real player from another school.</p>
        </div>
      )}

      {(phase === "asking" || phase === "feedback") && q && (
        <div className="card qcard">
          <div style={{ display: "flex", justifyContent: "space-between", gap: 8, flexWrap: "wrap" }}>
            <span className="kicker">Question {q.index + 1} of {view?.total ?? 5}</span>
            <span className="mono muted" aria-hidden="true">{(left / 1000).toFixed(1)}s</span>
          </div>
          <div className={`timer ${left < 3000 ? "low" : ""}`} role="progressbar" aria-label="Time left" aria-valuemin={0} aria-valuemax={total} aria-valuenow={left}>
            <span style={{ width: `${(left / total) * 100}%` }} />
          </div>
          <h1 className="qtext">{q.text}</h1>
          <div className="options">
            {q.options.map((o, i) => {
              let cls = "opt";
              if (result) {
                if (i === result.correct) cls += " right";
                else if (i === picked) cls += " wrong";
              }
              return (
                <button key={i} type="button" className={cls} disabled={picked !== null} onClick={() => answer(i)}>
                  <span className="k">{KEYS[i]}</span>
                  {o}
                </button>
              );
            })}
          </div>
          <p className={`flash ${result ? (result.points > 0 ? "good" : "bad") : ""}`} role="status">
            {result ? (result.points > 0 ? `Correct! +${result.points}` : result.late || picked === -1 ? "Time up!" : "Not quite.") : "\u00a0"}
          </p>
        </div>
      )}

      {phase === "finishing" && (
        <div className="card waiting">
          <img className="bob" src="/ink/stopwatch.svg" alt="" />
          <h2>You scored {you?.score ?? 0}</h2>
          <p className="muted">{view?.mode === "live" ? "Waiting for your rival to finish…" : "Working out the result…"}</p>
        </div>
      )}
    </main>
  );
}

// RoomWaiting shows the link to send a friend while the room waits for them.
function RoomWaiting({ id, short }: { id: string; short: string }) {
  const [copied, setCopied] = useState(false);
  const url = typeof window !== "undefined" ? `${window.location.origin}/p/${id}` : "";
  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      /* clipboard blocked: the link is still shown */
    }
  }
  return (
    <div className="card waiting">
      <img src="/ink/pennant.svg" alt="" style={{ width: 120 }} />
      <h2>Send this to your friend</h2>
      <p className="muted">The match starts the moment they open the link and pick their uni. Keep this page open.</p>
      <div className="actions" style={{ width: "100%" }}>
        <a className="btn btn-green" href={whatsapp(`Oya, come and play me on Rep Your Uni. Let's see who sabi pass between your uni and ${short}: ${url}`)} target="_blank" rel="noreferrer">
          Send on WhatsApp
        </a>
        <button className="btn btn-line" type="button" onClick={copy}>{copied ? "Link copied" : "Copy link"}</button>
      </div>
      <p className="muted mono" style={{ fontSize: 13, overflowWrap: "anywhere" }}>{url}</p>
      <p className="muted" style={{ fontSize: 13 }}><span className="dot live" aria-hidden="true" /> Waiting for your friend…</p>
    </div>
  );
}

function Side({ label, who, side, total, right }: { label: string; who: string; side?: { answered: number; score: number }; total: number; right?: boolean }) {
  return (
    <div className={`player ${right ? "right" : ""}`}>
      <div className="uni">{label}</div>
      <div className="who">{who}</div>
      <div className="pts">{side ? `${side.score} pts` : "\u00a0"}</div>
      <div className="pips" aria-label={side ? `${side.answered} of ${total} answered` : undefined}>
        {Array.from({ length: total }, (_, i) => (
          <span key={i} className={`pip ${side && i < side.answered ? "on" : ""}`} />
        ))}
      </div>
    </div>
  );
}
