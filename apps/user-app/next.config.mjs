import path from "path";
import { fileURLToPath } from "url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));

/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  transpilePackages: ["@medicine-finder/shared"],
  // Standalone server output for a small Docker runtime image.
  output: "standalone",
  // Trace files from the monorepo root so the workspace package is included.
  outputFileTracingRoot: path.join(__dirname, "../../"),
};

export default nextConfig;
