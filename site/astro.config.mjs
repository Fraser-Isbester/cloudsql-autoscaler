import { site } from "labs/theme";
import { defineConfig } from "astro/config";

export default defineConfig(
  site("cloudsql-autoscaler", {
    sidebar: [
      { label: "Use it", items: ["start", "daemon", "kubernetes"] },
      { label: "Understand it", items: ["decisions", "downtime"] },
      { label: "Look it up", items: ["cli", "machine-types"] },
    ],
  }),
);
