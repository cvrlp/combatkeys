import { Page } from "@/components/Page";
import { FriendRace } from "@/race/FriendRace";
import { KeyboardRequired } from "@/typing/KeyboardRequired";

export default function FriendRacePage() {
  return (
    <Page title="Private race">
      <KeyboardRequired>
        <FriendRace />
      </KeyboardRequired>
    </Page>
  );
}
