import { fail } from "@sveltejs/kit";
import { message, setError, type FormPathLeaves, type SuperValidated } from "sveltekit-superforms";
import { ValidationError } from "#lib/server/errors.ts";

type Form<T extends Record<string, unknown>> = SuperValidated<T, App.Superforms.Message>;

/**
 * Puts a `ValidationError` on the form, on its field or on the whole form, with status
 * 400. Anything else is a real failure and is rethrown.
 */
export function failWith<T extends Record<string, unknown>>(form: Form<T>, err: unknown) {
  if (!(err instanceof ValidationError)) throw err;

  const field = err.field && err.field in form.data ? (err.field as FormPathLeaves<T>) : "";
  return setError(form, field, err.message);
}

/**
 * Runs a service call for a form action and reports the outcome on the form: success
 * as a message, a `ValidationError` as an error (see `failWith`).
 */
export async function submitForm<T extends Record<string, unknown>>(
  form: Form<T>,
  run: () => Promise<unknown>,
  success: string
) {
  try {
    await run();
  } catch (err) {
    return failWith(form, err);
  }

  return message(form, { type: "success", text: success });
}

/**
 * For actions without a form, e.g. a button: a `ValidationError` as `fail(400, { error })`,
 * for the page to show. Anything else is a real failure and is rethrown.
 */
export function failAction(err: unknown) {
  if (!(err instanceof ValidationError)) throw err;
  return fail(400, { error: err.message });
}
