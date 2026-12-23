import { QuickRace } from "@/features/race/QuickRace";
import { Page } from "@/shared/components/Page";
import { KeyboardRequired } from "@/shared/typing/KeyboardRequired";

export default function QuickRacePage() {
  return (
    <Page>
      <KeyboardRequired>
        <QuickRace />
      </KeyboardRequired>
    </Page>
  );
}
