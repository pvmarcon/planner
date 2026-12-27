import type { NextConfig } from "next";

const goApiUrl = process.env.GO_API_URL || "http://127.0.0.1:47381";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${goApiUrl}/api/:path*`,
      },
    ];
  },
};

export default nextConfig;
