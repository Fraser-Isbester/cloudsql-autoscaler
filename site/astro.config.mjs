import { site } from "labs/theme";
import { defineConfig } from "astro/config";

export default defineConfig(
  site("cloudsql-autoscaler", {
    sidebar: [
      { label: "Guides", items: ["start", "daemon", "kubernetes"] },
      { label: "Concepts", items: ["scaling", "downtime"] },
      { label: "Reference", items: ["cli", "machine-types"] },
    ],
  }),
);
