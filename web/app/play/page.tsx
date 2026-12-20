import { Header } from "@/components/header";
import { Arena } from "./arena";

export const metadata = { title: "Match · Rep Your Uni", robots: { index: false } };

export default function PlayPage() {
  return (
    <div className="wrap narrow">
      <Header />
      <Arena />
    </div>
  );
}
