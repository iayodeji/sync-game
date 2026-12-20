import type { NextConfig } from "next";

const apiURL = process.env.API_URL ?? "http://localhost:8080";

const config: NextConfig = {
  output: "standalone",
  // The browser only talks to this site; /api is forwarded to the Go API,
  // including the live-room event stream.
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${apiURL}/api/:path*` }];
  },
  compress: false, // keep Server-Sent Events unbuffered
};

export default config;
