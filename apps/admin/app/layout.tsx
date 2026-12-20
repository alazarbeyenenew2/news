import type { Metadata } from "next";
import "./globals.css";
import { AdminProvider } from "@/lib/provider";

export const metadata: Metadata = {
  title: "Medicine Finder — Admin",
  description: "Approve pharmacies, manage trials and monitor the platform.",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body className="min-h-screen antialiased">
        <AdminProvider>{children}</AdminProvider>
      </body>
    </html>
  );
}
