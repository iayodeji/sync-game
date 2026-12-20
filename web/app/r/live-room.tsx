"use client";

import { useEffect, useState } from "react";
import { Logo } from "../logo";
import type { Result, RoomView } from "@/lib/room";
import { playLink } from "@/lib/site";

type Conn = "connecting" | "live" | "reconnecting" | "missing";

// roomCode reads the code from /r/CODE (or /r?code=CODE).
function roomCode(): string {
  const fromPath = window.location.pathname.match(/^\/r\/([^/]+)/)?.[1];
  const raw = fromPath ?? new URLSearchParams(window.location.search).get("code") ?? "";
  return decodeURIComponent(raw).toUpperCase().replace(/[^A-Z0-9]/g, "").slice(0, 4);
}

export function LiveRoom() {
  const [code, setCode] = useState("");
  const [room, setRoom] = useState<RoomView | null>(null);
  const [conn, setConn] = useState<Conn>("connecting");

  useEffect(() => {
    const c = roomCode();
    if (c.length === 4) setCode(c);
    else setConn("missing");
  }, []);

  useEffect(() => {
    if (!code) return;
    let es: EventSource | null = null;
    let stopped = false;
    // Check the room exists first so a bad code shows a clear message
    // instead of an endless reconnect.
    fetch(`/api/rooms/${code}`)
      .then((r) => {
        if (r.status === 404) {
          setConn("missing");
          return null;
        }
        return r.json() as Promise<RoomView>;
      })
      .then((first) => {
        if (!first || stopped) return;
        setRoom(first);
        es = new EventSource(`/api/rooms/${code}/events`);
        es.addEventListener("room", (e) => {
          setRoom(JSON.parse((e as MessageEvent).data));
          setConn("live");
        });
        es.onerror = () => setConn("reconnecting");
      })
      .catch(() => setConn("reconnecting"));
    return () => {
      stopped = true;
      es?.close();
    };
  }, [code]);

  return (
    <div className="wrap">
      <header className="top">
        <div style={{ display: "flex", alignItems: "center", gap: 12, flexWrap: "wrap" }}>
          <Logo />
          <span className="muted">/</span>
          <span className="muted">
            {code ? `Room ${code}` : "Live room"}
            {room ? ` · ${room.deck}` : ""}
          </span>
        </div>
        <span className="pill" role="status">
          <span className={`dot ${conn === "live" ? "live" : ""}`} aria-hidden="true" />
          {conn === "live" ? "Live" : conn === "missing" ? "Not found" : conn === "connecting" ? "Connecting…" : "Reconnecting…"}
        </span>
      </header>
      {conn === "missing" ? <Missing code={code} /> : room ? <Room room={room} /> : <Loading />}
    </div>
  );
}

function Loading() {
  return (
    <div className="card empty">
      <img src="/ink/stopwatch.svg" alt="" />
      <p className="muted">Loading the room…</p>
    </div>
  );
}

function Missing({ code }: { code: string }) {
  return (
    <div className="card empty">
      <img src="/ink/spider.svg" alt="" />
      <h2>{code ? `No game called ${code}` : "That room link looks wrong"}</h2>
      <p className="muted">Check the link from your WhatsApp chat, or start a new game.</p>
      <a className="btn btn-red" href={playLink()}>Start a game</a>
    </div>
  );
}

function Room({ room }: { room: RoomView }) {
  const [a, b] = room.players;
  const lead = a && b && a.score !== b.score ? (a.score > b.score ? 0 : 1) : -1;
  const syncs = room.history.filter((h) => h.kind === "readme" && h.in_sync).length;
  const readmes = room.history.filter((h) => h.kind === "readme").length;
  const snaps = room.history.filter((h) => h.kind === "snap" && h.winner >= 0 && h.ms);
  const fastest = snaps
    .map((h) => ({ name: room.players[h.winner]?.name, ms: h.ms![h.winner] }))
    .filter((x) => x.ms > 0)
    .sort((x, y) => x.ms - y.ms)[0];

  return (
    <main className="room">
      <div className="players">
        {room.players.map((p, i) => (
          <div key={i} className={`card player ${lead === i ? "lead" : ""}`}>
            <span className="avatar" aria-hidden="true">{p.name.slice(0, 1).toUpperCase()}</span>
            <div>
              <div className="name">{p.name}</div>
              <div className="status">{p.status}</div>
            </div>
            <span className="score" aria-label={`${p.score} points`}>{p.score}</span>
          </div>
        ))}
        {room.players.length < 2 && (
          <div className="card player">
            <span className="avatar" aria-hidden="true">?</span>
            <div>
              <div className="name">Waiting…</div>
              <div className="status">The second player hasn&apos;t joined yet</div>
            </div>
          </div>
        )}
      </div>

      <div className="grid2">
        <div className="main-col">
          <Now room={room} />
          {room.history.length > 0 && (
            <div className="card history">
              {[...room.history].reverse().map((h) => (
                <HistoryRow key={h.round} h={h} names={room.players.map((p) => p.name)} />
              ))}
            </div>
          )}
        </div>
        <aside className="side-col">
          <div className="card stat">
            <img src="/ink/stopwatch.svg" alt="" />
            <span className="muted" style={{ fontSize: 13 }}>Last move, webhook → saved</span>
            <span className="big">{room.latency_ms ? `${room.latency_ms} ms` : "— ms"}</span>
            <span className="muted" style={{ fontSize: 13 }}>Measured on the server for every tap.</span>
          </div>
          <div className="card stat">
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
              <h3 style={{ fontSize: 18 }}>You two so far</h3>
              <img src="/ink/trophy.svg" alt="" style={{ position: "static", width: 56 }} />
            </div>
            <div className="kv"><span className="muted">In sync</span><span>{syncs} of {readmes}</span></div>
            <div className="kv"><span className="muted">Fastest Snap</span><span>{fastest ? `${fastest.name} · ${fastest.ms} ms` : "—"}</span></div>
            <div className="kv"><span className="muted">Deck</span><span>{room.deck}</span></div>
          </div>
        </aside>
      </div>
    </main>
  );
}

function Now({ room }: { room: RoomView }) {
  const progress = `${Math.min(100, Math.round(((room.round - 1) / room.total) * 100))}%`;
  if (room.phase === "waiting") {
    return (
      <div className="card empty">
        <img src="/ink/phone.svg" alt="" />
        <h2>Waiting for the second player</h2>
        <p className="muted">The game starts the moment they tap the invite link.</p>
      </div>
    );
  }
  if (room.phase === "finished") {
    const [a, b] = room.players;
    const verdict = !b ? "Cancelled" : a.score === b.score ? `A draw at ${a.score}` : `${a.score > b.score ? a.name : b.name} wins`;
    return (
      <div className="card empty">
        <img src="/ink/trophy.svg" alt="" />
        <h2>{verdict}</h2>
        <p className="muted">{room.ended_by ? `Game ended early by ${room.ended_by}.` : "That's the full eight rounds."}</p>
        <a className="btn btn-red" href={playLink()}>Play again</a>
      </div>
    );
  }
  const snap = room.phase === "snap_ready" || room.phase === "snap_go";
  return (
    <div className="card question" aria-live="polite">
      <div style={{ display: "flex", justifyContent: "space-between", flexWrap: "wrap", gap: 8 }}>
        <span className="kicker">Round {room.round} of {room.total} · {snap ? "Snap" : "About you"}</span>
        {!snap && <span className="muted" style={{ fontSize: 13 }}>Answers stay hidden until both are in</span>}
      </div>
      {room.phase === "readme" && <span className="q">{room.question}</span>}
      {room.phase === "snap_ready" && <span className="q">Wait for it…</span>}
      {room.phase === "snap_go" && <span className="go">GO</span>}
      {room.phase === "reveal" && (
        <span className="q">{room.snap_next && room.round < room.total ? "Snap round next. Thumbs ready." : "Next question coming up…"}</span>
      )}
      <div className="bar"><span style={{ width: progress }} /></div>
      <div className="chips">
        {room.players.map((p, i) => (
          <span key={i} className={`chip ${p.done ? "done" : ""}`}>{p.name}: {p.status}</span>
        ))}
      </div>
    </div>
  );
}

function HistoryRow({ h, names }: { h: Result; names: string[] }) {
  if (h.kind === "snap") {
    const res = h.note
      ? `${h.note} · ${names[h.winner]} +3`
      : h.winner >= 0
        ? `${names[h.winner]} +3 · ${h.ms?.map((m, i) => `${names[i]} ${m ? m + " ms" : "—"}`).join(", ")}`
        : "No replies";
    return (
      <div className="hrow">
        <span className="n">R{h.round}</span>
        <span className="what">Snap</span>
        <span className={`badge ${h.winner >= 0 ? "hit" : ""}`}>Snap</span>
        <span className="res">{res}</span>
      </div>
    );
  }
  const pts = h.points.map((p, i) => (p ? `${names[i]} +${p}` : "")).filter(Boolean).join(" · ") || "No points";
  return (
    <div className="hrow">
      <span className="n">R{h.round}</span>
      <span className="what">
        {h.question}
        <br />
        <span className="muted" style={{ fontSize: 14 }}>
          {names[0]}: {h.answers?.[0]} · {names[1]}: {h.answers?.[1]}
        </span>
      </span>
      <span className={`badge ${h.in_sync ? "hit" : ""}`}>{h.in_sync ? "In sync" : "Different"}</span>
      <span className="res">{pts}</span>
    </div>
  );
}
