import { Footer, Header } from "@/components/header";
import { Result } from "./result";

export const metadata = { title: "Result · Rep Your Uni" };

// One page serves every result: the server answers /m/MATCH with it.
export default function ResultPage() {
  return (
    <div className="wrap narrow">
      <Header />
      <Result />
      <Footer />
    </div>
  );
}
