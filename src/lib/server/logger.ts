import pino from "pino";
import { dev } from "$app/env";
import { LOG_LEVEL } from "$app/env/private";

export const logger = pino({
  level: LOG_LEVEL,
  timestamp: pino.stdTimeFunctions.isoTime,
  formatters: {
    level: (label) => ({ level: label })
  },
  redact: {
    paths: ["*.password", "*.token", "*.secret", "*.headers.cookie", "*.headers.authorization"],
    censor: "[redacted]"
  },
  // Pretty output in development only. Production writes JSON lines to stdout.
  transport: dev ? { target: "pino-pretty", options: { colorize: true } } : undefined
});

export type Logger = typeof logger;
