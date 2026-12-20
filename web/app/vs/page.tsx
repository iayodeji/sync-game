import { Footer, Header } from "@/components/header";
import { Versus } from "./versus";

export const metadata = { title: "Rivalry · Rep Your Uni" };

export default function Page() {
  return (
    <div className="wrap narrow">
      <Header />
      <Versus />
      <Footer />
    </div>
  );
}
