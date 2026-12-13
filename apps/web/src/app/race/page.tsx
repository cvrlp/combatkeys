import { Page } from "@/components/Page";
import { PlayerGate } from "@/player/PlayerGate";
import { QuickRace } from "@/race/QuickRace";
import { KeyboardRequired } from "@/typing/KeyboardRequired";

export default function QuickRacePage() {
  return (
    <Page title="Quick race">
      <KeyboardRequired>
        <PlayerGate>
          <QuickRace />
        </PlayerGate>
      </KeyboardRequired>
    </Page>
  );
}
