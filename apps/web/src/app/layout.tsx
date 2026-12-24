import type { Metadata } from "next";
import { Ubuntu } from "next/font/google";
import { SiteFooter } from "@/site/SiteFooter";
import { SiteHeader } from "@/site/SiteHeader";
import "./globals.css";

const ubuntu = Ubuntu({
  variable: "--font-ubuntu",
  subsets: ["latin"],
  weight: ["400", "500"],
});

const address = process.env.SITE_ADDRESS;

export const metadata: Metadata = {
  metadataBase: address ? new URL(address) : null,
  title: "CombatKeys",
  description: "Typing tests and live typing races.",
  openGraph: { siteName: "CombatKeys", type: "website" },
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${ubuntu.variable} h-full antialiased`}>
      <body className="flex min-h-full flex-col">
        <SiteHeader />
        {children}
        <SiteFooter />
      </body>
    </html>
  );
}
