/**
 * An expected failure caused by user input (bad file, duplicate slug, …).
 * Its message is safe to show; form actions turn it into `fail(400, …)`.
 */
export class ValidationError extends Error {
  override name = "ValidationError";
}
