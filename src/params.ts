import { defineParams } from "@sveltejs/kit/params";
import { z } from "zod";

export const params = defineParams({
  /** A record id. Anything else is a 404 rather than a database error. */
  uuid: z.uuid()
});
