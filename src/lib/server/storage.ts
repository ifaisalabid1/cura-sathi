import { S3Client } from "bun";
import {
  R2_ACCESS_KEY_ID,
  R2_ENDPOINT,
  R2_PRIVATE_BUCKET,
  R2_PUBLIC_BUCKET,
  R2_SECRET_ACCESS_KEY
} from "$app/env/private";

const credentials = {
  endpoint: R2_ENDPOINT,
  accessKeyId: R2_ACCESS_KEY_ID,
  secretAccessKey: R2_SECRET_ACCESS_KEY,
  region: "auto"
};

/**
 * One client per bucket. Public images and private patient documents live in
 * separate buckets, so a misconfigured public domain can never expose a report.
 */
export const buckets = {
  public: new S3Client({ ...credentials, bucket: R2_PUBLIC_BUCKET }),
  private: new S3Client({ ...credentials, bucket: R2_PRIVATE_BUCKET })
} as const;

export type Visibility = keyof typeof buckets;
