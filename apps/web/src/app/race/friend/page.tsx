import type { Metadata } from "next";
import { FriendRace } from "@/features/race/FriendRace";
import { Page } from "@/shared/components/Page";

export const metadata: Metadata = {
  title: "Race your friends · CombatKeys",
};

export default function FriendRacePage() {
  return (
    <Page title="Private race">
      <FriendRace />
    </Page>
  );
}
