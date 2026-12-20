import type { Metadata } from "next";
import { LiveRoom } from "./live-room";

export const metadata: Metadata = { title: "Live room · Sync", robots: { index: false } };

// One static page serves every room: the Go server answers /r/CODE with it,
// and the room code is read from the address in the browser.
export default function RoomPage() {
  return <LiveRoom />;
}
