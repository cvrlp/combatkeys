import { readdirSync } from "node:fs";
import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";

const FEATURES = foldersIn("features");
const DOMAINS = ["player", "ranks", "typing"];
const BASICS = foldersIn("shared").filter((name) => !DOMAINS.includes(name));

function foldersIn(folder) {
  return readdirSync(new URL(`./src/${folder}`, import.meta.url));
}

function othersIn(folder, names, name) {
  return names.filter((other) => other !== name).map((other) => `./src/${folder}/${other}`);
}

const LAYERS = [
  {
    target: "./src/site",
    from: "./src/app",
    message: "site/ can't use app/.",
  },
  {
    target: "./src/features",
    from: ["./src/app", "./src/site"],
    message: "A feature can only use itself and shared/.",
  },
  ...FEATURES.map((name) => ({
    target: `./src/features/${name}`,
    from: othersIn("features", FEATURES, name),
    message: "Features can't use each other. Move what they share to shared/.",
  })),
  {
    target: "./src/shared",
    from: ["./src/app", "./src/site", "./src/features"],
    message: "shared/ can't use the layers above it.",
  },
  ...DOMAINS.map((name) => ({
    target: `./src/shared/${name}`,
    from: othersIn("shared", DOMAINS, name),
    message: "player/, ranks/ and typing/ can't use each other.",
  })),
  {
    target: BASICS.map((name) => `./src/shared/${name}`),
    from: DOMAINS.map((name) => `./src/shared/${name}`),
    message: "Only player/, ranks/ and typing/ can use the rest of shared/, not the other way around.",
  },
];

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  {
    files: ["src/**/*.{ts,tsx}"],
    rules: {
      "import/no-restricted-paths": ["error", { basePath: import.meta.dirname, zones: LAYERS }],
    },
  },
  {
    files: ["src/**/*.test.{ts,tsx}"],
    rules: {
      "no-restricted-syntax": [
        "error",
        { selector: "Program", message: "Unit tests go in tests/, in the same folders as in src/." },
      ],
    },
  },
  globalIgnores([
    ".next/**",
    "out/**",
    "build/**",
    "next-env.d.ts",
    "src/shared/api/schema.d.ts",
    "src/features/race/gen/**",
  ]),
]);

export default eslintConfig;
