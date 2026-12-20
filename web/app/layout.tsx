import type { Metadata } from "next";
import localFont from "next/font/local";
import "./globals.css";

// Fonts ship with the code (SIL Open Font License, see app/fonts/*-OFL.txt), so
// builds never need to download them.
const inter = localFont({ src: "./fonts/inter-latin.woff2", weight: "400 700", variable: "--font-inter", display: "swap" });
const grotesk = localFont({ src: "./fonts/spacegrotesk-latin.woff2", weight: "500 700", variable: "--font-grotesk", display: "swap" });

export const metadata: Metadata = {
  title: "Rep Your Uni — which Nigerian university is smartest?",
  description: "Pick your school, take on a student from another uni in five quick questions, and push your uni up the table.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${inter.variable} ${grotesk.variable}`}>
      <body>{children}</body>
    </html>
  );
}
