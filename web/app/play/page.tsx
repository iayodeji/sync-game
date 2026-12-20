import { notFound } from "next/navigation";
import { Logo } from "../logo";
import { Simulator } from "./simulator";

export const dynamic = "force-dynamic";
export const metadata = { title: "Simulator · Sync", robots: { index: false } };

// Two fake phones that talk to the API's dev simulator, so the whole game can
// be played without WhatsApp. Only available when DEV_SIMULATOR=1.
export default function PlayPage() {
  if (process.env.DEV_SIMULATOR !== "1") notFound();
  return (
    <div className="wrap">
      <header className="top">
        <Logo />
        <span className="pill">Simulator · messages never reach WhatsApp</span>
      </header>
      <Simulator />
    </div>
  );
}
