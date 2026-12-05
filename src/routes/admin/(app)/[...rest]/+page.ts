import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

// An unknown admin address gets the admin's own "not found" page, inside its layout.
export const load: PageLoad = () => {
  error(404, "There's no admin page at this address.");
};
