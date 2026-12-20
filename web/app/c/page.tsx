import { Footer, Header } from "@/components/header";
import { Challenge } from "./challenge";

export const metadata = { title: "You've been challenged · Rep Your Uni" };

export default function ChallengePage() {
  return (
    <div className="wrap narrow">
      <Header />
      <Challenge />
      <Footer />
    </div>
  );
}
