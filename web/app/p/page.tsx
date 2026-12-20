import { Footer, Header } from "@/components/header";
import { JoinRoom } from "./join";

export const metadata = { title: "You've been invited · Rep Your Uni" };

// One page serves every room link: the server answers /p/MATCH with it.
export default function Page() {
  return (
    <div className="wrap narrow">
      <Header />
      <JoinRoom />
      <Footer />
    </div>
  );
}
