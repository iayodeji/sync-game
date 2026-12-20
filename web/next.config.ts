import type { NextConfig } from "next";

const dev = process.env.NODE_ENV !== "production";
const apiURL = process.env.API_URL ?? "http://localhost:8080";

// In production the site is exported as plain files and served by the Go
// server (api/), so the site and /api share one address. In development,
// `next dev` forwards /api to a locally running Go server instead.
const config: NextConfig = dev
  ? {
      async rewrites() {
        return [
          { source: "/api/:path*", destination: `${apiURL}/api/:path*` },
          { source: "/u/:id", destination: "/u" },
          { source: "/vs/:x/:y", destination: "/vs" },
          { source: "/c/:run", destination: "/c" },
          { source: "/m/:id", destination: "/m" },
          { source: "/p/:id", destination: "/p" },
        ];
      },
    }
  : { output: "export", images: { unoptimized: true } };

export default config;
