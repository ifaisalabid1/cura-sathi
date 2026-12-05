import { toast } from "svelte-sonner";
import { superForm, type FormOptions, type SuperValidated } from "sveltekit-superforms";

type Message = App.Superforms.Message;

/**
 * `superForm` for admin pages: the action's success message appears as a toast, while
 * errors stay on the form next to what caused them.
 */
export function adminForm<T extends Record<string, unknown>>(
  form: SuperValidated<T, Message>,
  options: FormOptions<T, Message> = {}
) {
  return superForm(form, {
    ...options,
    // `onUpdate`, not `onUpdated`: it runs before the page reloads its data, which can
    // remove this form (e.g. "Take this case" disappears once the case is taken).
    async onUpdate(event) {
      const { valid, message } = event.form;
      if (valid && message?.type === "success") toast.success(message.text);
      await options.onUpdate?.(event);
    }
  });
}
