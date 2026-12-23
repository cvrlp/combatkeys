import type { Metadata } from "next";
import { AccountView } from "@/features/account/profile/AccountView";
import { Page } from "@/shared/components/Page";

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
