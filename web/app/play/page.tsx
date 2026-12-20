import { Logo } from "../logo";
import { Simulator } from "./simulator";

export const metadata = { title: "Simulator · Sync", robots: { index: false } };

// Two fake phones that talk to the API's dev simulator, so the whole game can
// be played without WhatsApp. The server says whether it is switched on.
export default function PlayPage() {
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
