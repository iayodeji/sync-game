"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { UniPicker } from "@/components/uni-picker";
import { api, getMe, getMeta, pathPart, savePlayer, uniMap, type Meta, type Player } from "@/lib/api";

type Info = { uni: string; name: string; score: number; category: string; code: string };

export function Challenge() {
  const router = useRouter();
  const [run, setRun] = useState("");
  const [info, setInfo] = useState<Info | null>(null);
  const [meta, setMeta] = useState<Meta | null>(null);
  const [me, setMe] = useState<Player | null>(null);
  const [uni, setUni] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [missing, setMissing] = useState(false);

  useEffect(() => {
    const r = pathPart(1);
    setRun(r);
    getMeta().then(setMeta);
    getMe().then((p) => {
      setMe(p);
      if (p) setUni(p.uni);
    });
    api<Info>(`/challenge/${r}`).then(setInfo).catch(() => setMissing(true));
  }, []);

  if (missing) {
    return (
      <div className="card waiting">
        <img src="/ink/spider.svg" alt="" />
        <h2>That challenge link doesn&apos;t work</h2>
        <Link className="btn btn-green" href="/#play">Play a game instead</Link>
      </div>
    );
  }
  if (!info || !meta) return <div className="card waiting"><p className="muted">Loading…</p></div>;

  const unis = uniMap(meta.unis);
  const theirs = unis[info.uni];
  const category = meta.categories.find((c) => c.id === info.category)?.label ?? info.category;

  async function accept() {
    if (!uni) {
      setError("Pick your university first.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (!me || me.uni !== uni) setMe(await savePlayer(uni, me?.name ?? "", info?.code));
      const { match } = await api<{ match: string }>(`/challenge/${run}`, { body: {} });
      router.push(`/play?m=${match}`);
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  }

  return (
    <main className="arena">
      <div className="card verdict">
        <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
          <span className="kicker red">You&apos;ve been challenged</span>
          <h1>
            {info.name || "Someone"} from {theirs?.short ?? info.uni} scored {info.score}.
          </h1>
          <p className="muted">
            Same five {category} questions, same 30 seconds each. Beat {info.score} and{" "}
            {uni && uni !== info.uni ? `${unis[uni]?.short} gains on ${theirs?.short}` : "your uni gains on theirs"}.
          </p>
        </div>
        <img src="/ink/clash.svg" alt="" />
      </div>
      <div className="card pad" style={{ display: "flex", flexDirection: "column", gap: 14 }}>
        <UniPicker unis={meta.unis} value={uni} onChange={setUni} />
        <button className="btn btn-green btn-big btn-wide" type="button" onClick={accept} disabled={busy}>
          {busy ? "Starting…" : "Accept the challenge"}
        </button>
        {error && <p className="error" role="alert">{error}</p>}
      </div>
    </main>
  );
}
