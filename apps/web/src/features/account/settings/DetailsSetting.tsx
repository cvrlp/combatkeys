"use client";

import { useEffect, useId, useState } from "react";
import type { components } from "@/shared/api/schema";
import { DONE, FAILURE, HINT, INPUT, LABEL, PRIMARY } from "@/features/account/form";
import { SETTINGS } from "@/features/account/wording";
import { api, type Details } from "@/shared/api/client";
import { SettingsSection } from "./SettingsSection";

type Field = keyof Details;
type Problems = Partial<Record<Field | "form", string>>;

const BIO_LIMIT = 250;
const EMPTY: Details = { bio: "", github: "", x: "", website: "" };

const REFUSALS: Partial<Record<components["schemas"]["Error"]["code"], [Field, string]>> = {
  invalid_bio: ["bio", SETTINGS.bioInvalid],
  bio_not_allowed: ["bio", SETTINGS.bioBlocked],
  invalid_github: ["github", SETTINGS.githubInvalid],
  invalid_x: ["x", SETTINGS.xInvalid],
  invalid_website: ["website", SETTINGS.websiteInvalid],
};

const BLOCKED_LINKS: [Field, RegExp][] = [
  ["github", /GitHub/],
  ["x", /X username/],
  ["website", /website/],
];

function refusal(error: components["schemas"]["Error"]): Problems {
  const known = REFUSALS[error.code];
  if (known) return { [known[0]]: known[1] };
  if (error.code === "link_not_allowed") {
    const field = BLOCKED_LINKS.find(([, names]) => names.test(error.message))?.[0] ?? "form";
    return { [field]: SETTINGS.linkBlocked };
  }
  return { form: SETTINGS.saveFailed };
}

interface BoxProps {
  field: Field;
  label: string;
  prefix?: string;
  type?: string;
  value: string;
  problem?: string;
  onChange: (value: string) => void;
}

function Box({ field, label, prefix, type = "text", value, problem, onChange }: BoxProps) {
  const id = useId();
  const input = (
    <input
      id={id}
      name={field}
      type={type}
      spellCheck={false}
      autoCapitalize="off"
      aria-invalid={problem !== undefined}
      aria-describedby={problem ? `${id}-problem` : undefined}
      value={value}
      onChange={(event) => onChange(event.target.value)}
      className={prefix ? "h-full min-w-0 flex-1 bg-transparent pr-3 text-base outline-none" : INPUT}
    />
  );
  return (
    <div>
      <label htmlFor={id} className={LABEL}>
        {label}
      </label>
      {prefix ? (
        <div
          aria-invalid={problem !== undefined}
          className="flex h-10 items-center rounded-lg bg-raised ring-1 ring-transparent transition-shadow focus-within:ring-muted aria-invalid:ring-error"
        >
          <span aria-hidden="true" className="pl-3 text-muted">
            {prefix}
          </span>
          {input}
        </div>
      ) : (
        input
      )}
      {problem && (
        <p id={`${id}-problem`} className={`${HINT} text-error`}>
          {problem}
        </p>
      )}
    </div>
  );
}

export function DetailsSetting({ name }: { name: string }) {
  const id = useId();
  const [details, setDetails] = useState<Details | null>(null);
  const [problems, setProblems] = useState<Problems>({});
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    let live = true;
    async function load() {
      try {
        const { data } = await api.GET("/v1/players/{name}", { params: { path: { name } } });
        if (!live) return;
        if (!data) throw new Error("GET /v1/players/{name} failed");
        setDetails({
          bio: data.bio ?? "",
          github: data.github ?? "",
          x: data.x ?? "",
          website: data.website ?? "",
        });
      } catch {
        if (live) setProblems({ form: SETTINGS.loadFailed });
      }
    }
    void load();
    return () => {
      live = false;
    };
  }, [name]);

  const shown = details ?? EMPTY;

  function change(field: Field, value: string) {
    setDetails({ ...shown, [field]: value });
    setProblems((old) => {
      const rest = { ...old };
      delete rest[field];
      delete rest.form;
      return rest;
    });
    setSaved(false);
  }

  async function save() {
    if (!details || busy) return;
    setBusy(true);
    setProblems({});
    setSaved(false);
    try {
      const { data, error } = await api.PUT("/v1/me/details", { body: details });
      if (data) {
        setDetails(data);
        setSaved(true);
      } else {
        setProblems(refusal(error));
      }
    } catch {
      setProblems({ form: SETTINGS.saveFailed });
    }
    setBusy(false);
  }

  return (
    <SettingsSection
      title="profile"
      description="Shown on your public profile. Leave a box empty to hide it."
    >
      <form
        noValidate
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void save();
        }}
      >
        <fieldset disabled={details === null} className="flex min-w-0 flex-col gap-4">
          <div>
            <label htmlFor={`${id}-bio`} className={LABEL}>
              bio
            </label>
            <textarea
              id={`${id}-bio`}
              name="bio"
              rows={4}
              maxLength={BIO_LIMIT}
              aria-invalid={problems.bio !== undefined}
              aria-describedby={`${id}-bio-problem ${id}-bio-count`}
              value={shown.bio}
              onChange={(event) => change("bio", event.target.value)}
              className={`${INPUT} h-auto resize-y py-2 leading-normal`}
            />
            <div className={`${HINT} flex justify-between gap-4`}>
              <p id={`${id}-bio-problem`} className="text-error">
                {problems.bio}
              </p>
              <p id={`${id}-bio-count`} className="shrink-0 text-muted tabular-nums">
                {shown.bio.length} / {BIO_LIMIT}
              </p>
            </div>
          </div>
          <Box
            field="github"
            label="github username"
            prefix="github.com/"
            value={shown.github}
            problem={problems.github}
            onChange={(value) => change("github", value)}
          />
          <Box
            field="x"
            label="x username"
            prefix="x.com/"
            value={shown.x}
            problem={problems.x}
            onChange={(value) => change("x", value)}
          />
          <Box
            field="website"
            label="website"
            type="url"
            value={shown.website}
            problem={problems.website}
            onChange={(value) => change("website", value)}
          />
        </fieldset>
        <div>
          <button type="submit" disabled={!details || busy} className={`${PRIMARY} px-5`}>
            Save profile
          </button>
          {saved && (
            <p role="status" className={DONE}>
              {SETTINGS.profileSaved}
            </p>
          )}
          {problems.form && (
            <p role="alert" className={FAILURE}>
              {problems.form}
            </p>
          )}
        </div>
      </form>
    </SettingsSection>
  );
}
