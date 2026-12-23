import type { Metadata } from "next";
import { SignInScreen } from "@/features/account/sign-in/SignInScreen";
import { Page } from "@/shared/components/Page";

export const metadata: Metadata = {
  title: "Sign in · CombatKeys",
};

export default function SignInPage() {
  return (
    <Page title="Sign in or create an account">
      <SignInScreen />
    </Page>
  );
}
