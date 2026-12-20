import type { Metadata } from "next";
import { LiveRoom } from "./live-room";

export async function generateMetadata({ params }: { params: Promise<{ code: string }> }): Promise<Metadata> {
  const { code } = await params;
  return { title: `Room ${code.toUpperCase()} · Sync`, robots: { index: false } };
}

export default async function RoomPage({ params }: { params: Promise<{ code: string }> }) {
  const { code } = await params;
  return <LiveRoom code={code.toUpperCase().replace(/[^A-Z0-9]/g, "").slice(0, 4)} />;
}
