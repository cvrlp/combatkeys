export const USERNAME_RULE = "3–16 letters, numbers, _ . or -, not starting with a dot.";

export const MESSAGES = {
  wrongSignIn: "Wrong email or password.",
  otherMethod:
    "This email already has an account. Sign in the way you did before, then add this method in settings.",
  emailTaken: "This email already has an account.",
  captchaFailed: "The bot check failed. Try again.",
  banned: "This account has been banned.",
  failed: "Couldn't sign in. Try again.",
  nameTaken: "That name is taken.",
  nameBlocked: "That name isn't allowed.",
  emailsDiffer: "The emails don't match.",
  passwordsDiffer: "The passwords don't match.",
  notAnEmail: "That isn't an email address.",
  tooManyEmails: "Too many emails. Try again in 10 minutes.",
  resetFailed: "Couldn't send the link. Try again.",
  resetSent: "If an account uses that email, a reset link is on its way.",
};

export const SETTINGS = {
  verifyEmail: "Check your inbox to verify your email.",
  verificationSent: "Sent. Check your inbox.",
  signInAgain: "For your safety, sign in again to do this.",
  noFirebaseUser: "Sign in again to change these settings.",
  otherAccount: "That sign-in belongs to another account.",
  confirmDelete: "Delete your account and everything in it? This can't be undone.",
  bioBlocked: "Your bio has a word that isn't allowed.",
  bioInvalid: "Your bio can use up to 250 letters, numbers and keyboard symbols, on 5 lines.",
  githubInvalid: "That isn't a GitHub username.",
  xInvalid: "That isn't an X username.",
  websiteInvalid: "Use a full link that starts with https://.",
  linkBlocked: "That link isn't allowed.",
  profileSaved: "Profile saved.",
  passwordSaved: "Password saved.",
  leaderboardRule: "Accounts appear after 30 minutes of typing.",
  hiddenHint: "Your profile and results stay visible.",
  noResults: "No results yet.",
  saveFailed: "Couldn't save. Try again.",
  loadFailed: "Couldn't load this. Reload the page to try again.",
  signOutFailed: "Couldn't sign out. Try again.",
};

export function nameChangeDate(date: string): string {
  return `You can change your name again on ${date}.`;
}

export function linkSent(email: string): string {
  return `A link is on its way to ${email}.`;
}
