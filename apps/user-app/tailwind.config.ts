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
        // Elegant berry-rose accent for an occasion-wear rental storefront.
        brand: {
          DEFAULT: "#b23a66",
          dark: "#8f2c50",
          light: "#fbe8ef",
        },
        gold: "#c29a4a",
        ink: "#1c1917",
        cream: "#faf7f3",
      },
      fontFamily: {
        sans: ["var(--font-sans)", "ui-sans-serif", "system-ui", "sans-serif"],
      },
    },
  },
  plugins: [],
};

export default config;
