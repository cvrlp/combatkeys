import type { Metadata } from "next";
import { QuickRace } from "@/features/race/QuickRace";
import { Page } from "@/shared/components/Page";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";

export const metadata: Metadata = {
  title: "Quick race · CombatKeys",
};

export default function QuickRacePage() {
  return (
    <Page>
      <KeyboardRequired>
        <QuickRace />
      </KeyboardRequired>
    </Page>
  );
}
