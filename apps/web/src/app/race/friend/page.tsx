import type { Metadata } from "next";
import { FriendRace } from "@/features/race/FriendRace";
import { Page } from "@/shared/components/Page";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";

export const metadata: Metadata = {
  title: "Race your friends · CombatKeys",
};

export default function FriendRacePage() {
  return (
    <Page title="Private race">
      <KeyboardRequired>
        <FriendRace />
      </KeyboardRequired>
    </Page>
  );
}
