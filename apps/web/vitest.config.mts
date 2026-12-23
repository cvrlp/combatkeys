import { defineConfig } from "vitest/config";

export default defineConfig({
  resolve: {
    tsconfigPaths: true,
  },
  test: {
    include: ["*.test.ts", "src/**/*.test.ts"],
  },
});
