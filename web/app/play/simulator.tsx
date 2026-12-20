"use client";

import { useCallback, useEffect, useRef, useState } from "react";

type Out = {
  kind: "text" | "buttons" | "list";
  body: string;
  buttons?: { id: string; title: string }[];
  list_button?: string;
  rows?: { id: string; title: string; description?: string }[];
};
type Msg = { id: number; direction: "in" | "out"; payload: Out & { body: string }; at: string };
type Person = { phone: string; name: string };

const people: Person[] = [
  { phone: "2348011111111", name: "Tolu" },
  { phone: "2348022222222", name: "Dami" },
];

async function sendAs(p: Person, body: { text?: string; reply_id?: string; reply_title?: string }) {
  await fetch("/api/dev/inbound", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ phone: p.phone, name: p.name, ...body }),
  });
}

export function Simulator() {
  const [enabled, setEnabled] = useState<boolean | null>(null);
  useEffect(() => {
    fetch("/api/config")
      .then((r) => r.json())
      .then((c: { simulator: boolean }) => setEnabled(c.simulator))
      .catch(() => setEnabled(false));
  }, []);
  if (enabled === null) return <p className="muted">Loading…</p>;
  if (!enabled) {
    return (
      <div className="card empty">
        <img src="/ink/phone.svg" alt="" />
        <h2>The simulator is off</h2>
        <p className="muted">This server talks to real WhatsApp. Message the Sync number to play.</p>
      </div>
    );
  }
  return (
    <div className="sim">
      <Phone me={people[0]} other={people[1]} />
      <Phone me={people[1]} other={people[0]} />
    </div>
  );
}

function Phone({ me, other }: { me: Person; other: Person }) {
  const [msgs, setMsgs] = useState<Msg[]>([]);
  const [draft, setDraft] = useState("");
  const [openList, setOpenList] = useState<number | null>(null);
  const last = useRef(0);
  const scroller = useRef<HTMLDivElement>(null);

  const poll = useCallback(async () => {
    const r = await fetch(`/api/dev/messages?phone=${me.phone}&after=${last.current}`);
    if (!r.ok) return;
    const next: Msg[] = await r.json();
    if (next.length) {
      last.current = next[next.length - 1].id;
      setMsgs((m) => [...m, ...next]);
    }
  }, [me.phone]);

  useEffect(() => {
    poll();
    const t = setInterval(poll, 300);
    return () => clearInterval(t);
  }, [poll]);

  useEffect(() => {
    scroller.current?.scrollTo({ top: scroller.current.scrollHeight });
  }, [msgs.length]);

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!draft.trim()) return;
    sendAs(me, { text: draft.trim() });
    setDraft("");
  };

  return (
    <section className="phone" aria-label={`${me.name}'s phone`}>
      <div className="bar-top">
        <span className="av" aria-hidden="true">S</span>
        <div>
          <div style={{ fontWeight: 600 }}>Sync</div>
          <div className="muted" style={{ fontSize: 12 }}>{me.name}&apos;s phone · +{me.phone}</div>
        </div>
      </div>
      <div className="msgs" ref={scroller}>
        {msgs.length === 0 && <p className="muted" style={{ fontSize: 14 }}>Send “play” to start, or wait for an invite.</p>}
        {msgs.map((m) =>
          m.direction === "in" ? (
            <div key={m.id} className="bubble in">{m.payload.body || "(sticker)"}</div>
          ) : (
            <div key={m.id} className="bubble out">
              <Body text={m.payload.body} other={other} />
              {m.payload.kind === "buttons" && (
                <div className="opts">
                  {m.payload.buttons?.map((b) => (
                    <button key={b.id} type="button" onClick={() => sendAs(me, { reply_id: b.id, reply_title: b.title })}>
                      {b.title}
                    </button>
                  ))}
                </div>
              )}
              {m.payload.kind === "list" && (
                <div className="opts">
                  {openList === m.id ? (
                    m.payload.rows?.map((r) => (
                      <button key={r.id} type="button" onClick={() => { setOpenList(null); sendAs(me, { reply_id: r.id, reply_title: r.title }); }}>
                        {r.title}
                        {r.description && <small>{r.description}</small>}
                      </button>
                    ))
                  ) : (
                    <button type="button" onClick={() => setOpenList(m.id)}>{m.payload.list_button}</button>
                  )}
                </div>
              )}
            </div>
          ),
        )}
      </div>
      <form className="compose" onSubmit={submit}>
        <label className="sr" htmlFor={`draft-${me.phone}`} style={{ position: "absolute", left: -9999 }}>Message as {me.name}</label>
        <input id={`draft-${me.phone}`} value={draft} onChange={(e) => setDraft(e.target.value)} placeholder="Message" autoComplete="off" />
        <button className="btn btn-red" type="submit">Send</button>
      </form>
    </section>
  );
}

// Body renders message text with links. A wa.me invite becomes a button that
// sends the JOIN message from the other simulated phone.
function Body({ text, other }: { text: string; other: Person }) {
  const parts = text.split(/(https?:\/\/\S+)/g);
  return (
    <div>
      {parts.map((part, i) => {
        if (!/^https?:\/\//.test(part)) return <span key={i}>{part.replace(/\*/g, "")}</span>;
        const join = part.match(/wa\.me\/\d+\?text=JOIN\+([A-Z0-9]{4})/);
        if (join) {
          return (
            <span key={i} className="opts" style={{ display: "flex" }}>
              <button type="button" onClick={() => sendAs(other, { text: `JOIN ${join[1]}` })}>
                Tap as {other.name} to join {join[1]}
              </button>
            </span>
          );
        }
        return <a key={i} href={part} target="_blank" rel="noreferrer">{part}</a>;
      })}
    </div>
  );
}
