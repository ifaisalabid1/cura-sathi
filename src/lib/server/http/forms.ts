import { message, setError, type FormPathLeaves, type SuperValidated } from "sveltekit-superforms";
import { ValidationError } from "#lib/server/errors.ts";

type Form<T extends Record<string, unknown>> = SuperValidated<T, App.Superforms.Message>;

/**
 * Runs a service call for a form action and reports the outcome on the form: success
 * as a message, a `ValidationError` as an error on its field (or the whole form) with
 * status 400. Anything else is a real failure and is rethrown.
 */
export async function submitForm<T extends Record<string, unknown>>(
  form: Form<T>,
  run: () => Promise<unknown>,
  success: string
) {
  try {
    await run();
  } catch (err) {
    if (!(err instanceof ValidationError)) throw err;

    const field = err.field && err.field in form.data ? (err.field as FormPathLeaves<T>) : "";
    return setError(form, field, err.message);
  }

  return message(form, { type: "success", text: success });
}
