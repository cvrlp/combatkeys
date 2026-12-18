import type { Metadata } from "next";
import { AccountView } from "@/account/AccountView";
import { Page } from "@/components/Page";

export const metadata: Metadata = {
  title: "Your account · CombatKeys",
};

export default function AccountPage() {
  return (
    <Page title="Your account">
      <AccountView />
    </Page>
  );
}
