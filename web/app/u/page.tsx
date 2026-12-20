import { Footer, Header } from "@/components/header";
import { UniPage } from "./uni";

export const metadata = { title: "University · Rep Your Uni" };

export default function Page() {
  return (
    <div className="wrap narrow">
      <Header />
      <UniPage />
      <Footer />
    </div>
  );
}
