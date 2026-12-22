import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  transpilePackages: ["@combatkeys/engine"],
  cacheComponents: true,
  partialPrefetching: true,
  async redirects() {
    const address = process.env.SITE_ADDRESS;
    if (!address) return [];
    return [
      {
        source: "/:path*",
        missing: [{ type: "header", key: "x-visitor" }],
        destination: `${address}/:path*`,
        permanent: false,
      },
    ];
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
