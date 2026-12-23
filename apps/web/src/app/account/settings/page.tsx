import type { Metadata } from "next";
import { SettingsView } from "@/features/account/settings/SettingsView";
import { Page } from "@/shared/components/Page";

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
