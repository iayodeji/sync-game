"use client";

import { useState } from "react";
import { inviteURL, whatsapp, type Player } from "@/lib/api";

// InviteCard lets a player grow their uni's squad with a personal link. Anyone
// who joins through it is counted as their recruit.
export function InviteCard({ me, unis, players }: { me: Player; unis: Record<string, { short: string }>; players?: number }) {
  const [copied, setCopied] = useState(false);
  const short = unis[me.uni]?.short ?? me.uni;
  const url = inviteURL(me.code);
  const text = `${short} needs you. I'm repping ${short} on Rep Your Uni, the quiz war between Nigerian universities. Join and help us climb the table: `;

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
    <div className="card pad invite">
      <span className="kicker">Grow the {short} squad</span>
      <h3 style={{ fontSize: 20, marginTop: 4 }}>Bring your people</h3>
      <p className="muted" style={{ fontSize: 14 }}>
        More players means more wins for {short}. You&apos;ve brought <strong>{me.recruits}</strong>{" "}
        {me.recruits === 1 ? "person" : "people"}
        {players !== undefined && players > 0 ? `, and ${short} has ${players} player${players === 1 ? "" : "s"}` : ""}.
      </p>
      <div className="actions">
        <a className="btn btn-green" href={whatsapp(text + url)} target="_blank" rel="noreferrer">Invite on WhatsApp</a>
        <button className="btn btn-line" type="button" onClick={copy}>{copied ? "Link copied" : "Copy invite link"}</button>
      </div>
    </div>
  );
}
