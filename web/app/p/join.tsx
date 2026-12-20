"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { UniPicker } from "@/components/uni-picker";
import { api, getMe, getMeta, pathPart, savePlayer, uniMap, type Meta, type Player } from "@/lib/api";

type Room = { host: { code: string; uni: string; name: string }; category: string; status: string };

export function JoinRoom() {
  const router = useRouter();
  const [id, setId] = useState("");
  const [room, setRoom] = useState<Room | null>(null);
  const [meta, setMeta] = useState<Meta | null>(null);
  const [me, setMe] = useState<Player | null>(null);
  const [uni, setUni] = useState("");
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [missing, setMissing] = useState(false);

  useEffect(() => {
    const m = pathPart(1);
    setId(m);
    getMeta().then(setMeta);
    getMe().then((p) => {
      setMe(p);
      if (p) {
        setUni(p.uni);
        setName(p.name);
      }
    });
    api<Room>(`/rooms/${m}`).then(setRoom).catch(() => setMissing(true));
  }, []);

  if (missing) {
    return (
      <div className="card waiting">
        <img src="/ink/spider.svg" alt="" />
        <h2>That invite link doesn&apos;t work</h2>
        <Link className="btn btn-green" href="/#play">Play a game instead</Link>
      </div>
    );
  }
  if (!room || !meta) return <div className="card waiting"><p className="muted">Loading…</p></div>;

  const unis = uniMap(meta.unis);
  const host = unis[room.host.uni]?.short ?? room.host.uni;
  const category = meta.categories.find((c) => c.id === room.category)?.label ?? room.category;

  if (room.status !== "waiting") {
    return (
      <div className="card waiting">
        <img src="/ink/clash.svg" alt="" />
        <h2>This match has already started or ended</h2>
        <p className="muted">Ask {room.host.name || "your friend"} for a new link, or find a rival from another uni.</p>
        <Link className="btn btn-green" href="/#play">Find a rival</Link>
      </div>
    );
  }

  async function join() {
    if (!uni) {
      setError("Pick your university first.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (!me || me.uni !== uni || me.name !== name.trim()) setMe(await savePlayer(uni, name, room!.host.code));
      await api(`/rooms/${id}/join`, { body: {} });
      router.push(`/play?m=${id}`);
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  }

  return (
    <main className="arena">
      <div className="card verdict">
        <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
          <span className="kicker red">You&apos;ve been invited</span>
          <h1>
            {room.host.name || "A friend"} from {host} wants to play you.
          </h1>
          <p className="muted">
            Five {category} questions, 30 seconds each, live. {uni && uni !== room.host.uni ? `The winner's uni climbs the table.` : "Different unis? The result moves the table."}
          </p>
        </div>
        <img src="/ink/clash.svg" alt="" />
      </div>
      <div className="card pad" style={{ display: "flex", flexDirection: "column", gap: 14 }}>
        <UniPicker unis={meta.unis} value={uni} onChange={setUni} />
        <label className="field" htmlFor="name">
          Your name (optional)
          <input id="name" value={name} maxLength={20} onChange={(e) => setName(e.target.value)} placeholder="e.g. Dami" autoComplete="nickname" />
        </label>
        <button className="btn btn-green btn-big btn-wide" type="button" onClick={join} disabled={busy}>
          {busy ? "Joining…" : `Play ${host}`}
        </button>
        {error && <p className="error" role="alert">{error}</p>}
      </div>
    </main>
  );
}
