import { expect, test } from "vitest";
import { readEmailLink } from "@/features/account/email-link/emailLink";

test("reads the kind of link and its code", () => {
  expect(readEmailLink("?mode=verifyEmail&oobCode=a%26b")).toEqual({
    mode: "verifyEmail",
    code: "a&b",
  });
  expect(readEmailLink("?oobCode=x&mode=resetPassword&lang=en")).toEqual({
    mode: "resetPassword",
    code: "x",
  });
  expect(readEmailLink("?mode=verifyAndChangeEmail&oobCode=x")).toEqual({
    mode: "verifyAndChangeEmail",
    code: "x",
  });
});

test("refuses links it doesn't know", () => {
  for (const search of ["", "?mode=verifyEmail", "?mode=verifyEmail&oobCode=", "?oobCode=x", "?mode=signIn&oobCode=x", "?mode=toString&oobCode=x"]) {
    expect(readEmailLink(search)).toBeNull();
  }
});
