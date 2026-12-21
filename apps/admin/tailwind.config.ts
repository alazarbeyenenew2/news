import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "../../packages/shared/src/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        brand: { DEFAULT: "#b23a66", dark: "#8f2c50", light: "#fbe8ef" },
        gold: "#c29a4a",
        ink: "#1c1917",
      },
    },
  },
  plugins: [],
};

export default config;
