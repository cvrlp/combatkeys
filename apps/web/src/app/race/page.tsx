import { Page } from "@/components/Page";
import { QuickRace } from "@/race/QuickRace";
import { KeyboardRequired } from "@/typing/KeyboardRequired";

export default function QuickRacePage() {
  return (
    <Page>
      <KeyboardRequired>
        <QuickRace />
      </KeyboardRequired>
    </Page>
  );
}
