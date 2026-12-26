import type { Metadata } from "next";
import { EmailLinkScreen } from "@/features/account/email-link/EmailLinkScreen";
import { Page } from "@/shared/components/Page";

export const metadata: Metadata = {
  title: "Your email · CombatKeys",
  robots: { index: false },
};

export default function EmailLinkPage() {
  return (
    <Page>
      <EmailLinkScreen />
    </Page>
  );
}
