import { defineConfig } from "vite";

const backend = process.env.ARIS_STUDY_API || "http://127.0.0.1:8080";

export default defineConfig({
  server: {
    proxy: {
      "/auth": backend,
      "/billing": backend,
      "/catalog": backend,
      "/courses": backend,
      "/learners": backend,
      "/events": backend,
      "/healthz": backend,
      "/runtime-config": backend,
      "/debug": backend,
      "/works": backend,
      "/activities": backend,
      "/reading-guides": backend,
      "/source-packets": backend,
      "/vendor": backend,
    },
  },
  preview: {
    proxy: {
      "/auth": backend,
      "/billing": backend,
      "/catalog": backend,
      "/courses": backend,
      "/learners": backend,
      "/events": backend,
      "/healthz": backend,
      "/runtime-config": backend,
      "/debug": backend,
      "/works": backend,
      "/activities": backend,
      "/reading-guides": backend,
      "/source-packets": backend,
      "/vendor": backend,
    },
  },
});
