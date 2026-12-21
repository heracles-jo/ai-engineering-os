import { fileURLToPath } from "node:url";

import { defineConfig } from "vitest/config";

// Unit tests of what the console decides without a page: the stream
// client, the presence rule, the API client, and the contract it is
// written against. They run in Node: nothing here renders.
export default defineConfig({
  resolve: { alias: { "@": fileURLToPath(new URL(".", import.meta.url)) } },
  test: { environment: "node", include: ["lib/**/*.test.ts"] },
});
