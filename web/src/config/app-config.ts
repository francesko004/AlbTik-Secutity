import { t } from "@/i18n";

import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "ALBTIK",
  version: packageJson.version,
  copyright: `© ${currentYear}, ALBTIK CYBERSECURITY. All rights reserved.`,
  meta: {
    title: t("ALBTIK CYBERSECURITY — Enterprise Penetration Testing Platform"),
    description: t("Enterprise autonomous penetration testing platform powered by LLM-driven multi-agent offensive security"),
  },
};
