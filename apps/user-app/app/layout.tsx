import type { Metadata, Viewport } from "next";
import Script from "next/script";
import "./globals.css";
import { AppProvider } from "@/lib/provider";
import { BottomNav } from "@/components/BottomNav";

export const metadata: Metadata = {
  title: "Qeme — Rent Occasion Wear",
  description:
    "Rent Habesha kemis, wedding, formal and event clothes from shops near you.",
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  maximumScale: 1,
  userScalable: false,
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <head>
        <Script
          src="https://telegram.org/js/telegram-web-app.js"
          strategy="beforeInteractive"
        />
      </head>
      <body className="min-h-screen bg-cream text-ink antialiased">
        <AppProvider>
          <div className="mx-auto min-h-screen max-w-md bg-cream pb-20">
            {children}
          </div>
          <BottomNav />
        </AppProvider>
      </body>
    </html>
  );
}
