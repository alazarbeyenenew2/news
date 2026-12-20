import { RenterProvider } from "@/lib/renter-provider";

export default function OwnerLayout({ children }: { children: React.ReactNode }) {
  return <RenterProvider>{children}</RenterProvider>;
}
