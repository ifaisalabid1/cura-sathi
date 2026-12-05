/** Staff work in India, so times show in Indian time whatever the device's clock says. */
const dateTime = new Intl.DateTimeFormat("en-IN", {
  dateStyle: "medium",
  timeStyle: "short",
  timeZone: "Asia/Kolkata"
});

/** `5 Dec 2026, 8:30 pm` */
export function formatDateTime(date: Date): string {
  return dateTime.format(date);
}

const regionNames = new Intl.DisplayNames(["en"], { type: "region" });

/** `BD` → `Bangladesh`. */
export function countryName(code: string): string {
  return regionNames.of(code) ?? code;
}

const fileSize = new Intl.NumberFormat("en", { maximumFractionDigits: 1 });

/** `840 KB`, `2.4 MB`. */
export function formatFileSize(bytes: number): string {
  if (bytes < 1024 * 1024) return `${fileSize.format(Math.max(1, Math.round(bytes / 1024)))} KB`;
  return `${fileSize.format(bytes / (1024 * 1024))} MB`;
}
