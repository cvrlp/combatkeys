import { FriendRace } from "@/features/race/FriendRace";
import { Page } from "@/shared/components/Page";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";

export default function FriendRacePage() {
  return (
    <Page title="Private race">
      <KeyboardRequired>
        <FriendRace />
      </KeyboardRequired>
    </Page>
  );
}
