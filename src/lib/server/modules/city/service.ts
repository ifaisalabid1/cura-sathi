import { error } from "@sveltejs/kit";
import { db } from "#lib/server/db/index.ts";
import { isStillReferenced } from "#lib/server/db/errors.ts";
import { ValidationError } from "#lib/server/errors.ts";
import { withContentHtml } from "#lib/server/rich-text.ts";
import { publicPath } from "#lib/public-paths.ts";
import { changesBetween, recordAudit } from "../audit/service.ts";
import { assertPublicImages } from "../media/service.ts";
import { redirectMovedPage } from "../redirect/service.ts";
import { authorize, type Actor } from "../shared/actor.ts";
import type { ListQuery } from "../shared/listing.ts";
import { statusValues, type PublishStatus } from "../shared/publishing.ts";
import { rethrowSlugTaken, slugFor } from "../shared/slug.ts";
import {
  countPublishedHospitalsIn,
  deleteCityById,
  findCityById,
  findCityForUpdate,
  insertCity,
  listCities,
  listCityOptions,
  updateCityById,
  type City
} from "./repository.ts";
import type { CityInput } from "./schemas.ts";

const ENTITY = "city";
const SLUG_CONSTRAINT = "city_slug_unique";

export type { City };

export function getCities(query: ListQuery) {
  return listCities(query);
}

export function getCityOptions() {
  return listCityOptions();
}

export async function getCity(id: string): Promise<City> {
  const found = await findCityById(id);
  if (!found) error(404, "City not found.");

  return found;
}

export async function createCity(actor: Actor, input: CityInput): Promise<City> {
  authorize(actor, { catalogue: ["create"] });
  const slug = slugFor(input.name, input.slug);

  try {
    return await db.transaction(async (tx) => {
      await assertPublicImages({ imageId: input.imageId }, tx);
      const created = await insertCity(withContentHtml({ ...input, slug }), tx);
      await recordAudit(tx, actor, {
        action: `${ENTITY}.create`,
        entityType: ENTITY,
        entityId: created.id,
        changes: changesBetween({}, created)
      });

      return created;
    });
  } catch (err) {
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function updateCity(actor: Actor, id: string, input: CityInput): Promise<City> {
  authorize(actor, { catalogue: ["update"] });
  const slug = slugFor(input.name, input.slug);

  try {
    return await db.transaction(async (tx) => {
      const before = await findCityForUpdate(id, tx);
      if (!before) error(404, "City not found.");
      await assertPublicImages({ imageId: input.imageId }, tx);

      const after = await updateCityById(id, withContentHtml({ ...input, slug }), tx);

      // A page that was ever public may be indexed or linked: keep its old URL working.
      if (before.publishedAt && before.slug !== after.slug) {
        await redirectMovedPage(publicPath.city(before.slug), publicPath.city(after.slug), tx);
      }

      const changes = changesBetween(before, after);
      if (Object.keys(changes).length > 0) {
        await recordAudit(tx, actor, {
          action: `${ENTITY}.update`,
          entityType: ENTITY,
          entityId: id,
          changes
        });
      }

      return after;
    });
  } catch (err) {
    rethrowSlugTaken(err, SLUG_CONSTRAINT);
  }
}

export async function setCityStatus(
  actor: Actor,
  id: string,
  status: PublishStatus
): Promise<City> {
  authorize(actor, { catalogue: ["publish"] });

  return db.transaction(async (tx) => {
    const before = await findCityForUpdate(id, tx);
    if (!before) error(404, "City not found.");
    if (before.status === status) return before;

    if (before.status === "published") {
      const live = await countPublishedHospitalsIn(id, tx);
      if (live > 0) {
        throw new ValidationError(
          `This city has published hospitals (${live}). Unpublish or move them first.`
        );
      }
    }

    const after = await updateCityById(id, statusValues(before, status), tx);
    await recordAudit(tx, actor, {
      action: `${ENTITY}.status_change`,
      entityType: ENTITY,
      entityId: id,
      changes: changesBetween(before, after)
    });

    return after;
  });
}

export async function deleteCity(actor: Actor, id: string): Promise<void> {
  authorize(actor, { catalogue: ["delete"] });

  try {
    await db.transaction(async (tx) => {
      const before = await findCityForUpdate(id, tx);
      if (!before) return;
      if (before.status === "published") {
        throw new ValidationError("Unpublish this city before deleting it.");
      }

      await deleteCityById(id, tx);
      await recordAudit(tx, actor, {
        action: `${ENTITY}.delete`,
        entityType: ENTITY,
        entityId: id,
        changes: changesBetween(before, {})
      });
    });
  } catch (err) {
    if (isStillReferenced(err)) {
      throw new ValidationError(
        "Hospitals are still listed in this city. Move or delete them first."
      );
    }
    throw err;
  }
}
