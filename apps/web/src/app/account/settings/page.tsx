import type { Metadata } from "next";
import { SettingsView } from "@/account/SettingsView";
import { Page } from "@/components/Page";

export const metadata: Metadata = {
  title: "Settings · CombatKeys",
};

export default function SettingsPage() {
  return (
    <Page title="Settings">
      <SettingsView />
    </Page>
  );
}
