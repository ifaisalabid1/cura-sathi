CREATE TYPE "public"."media_visibility" AS ENUM('public', 'private');--> statement-breakpoint
CREATE TABLE "media" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"visibility" "media_visibility" NOT NULL,
	"key" text NOT NULL,
	"mime_type" text NOT NULL,
	"size_bytes" integer NOT NULL,
	"width" integer,
	"height" integer,
	"alt" text,
	"original_name" text,
	"uploaded_by_id" text,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	CONSTRAINT "media_size_positive" CHECK ("media"."size_bytes" > 0),
	CONSTRAINT "media_dimensions_pair" CHECK (("media"."width" is null) = ("media"."height" is null))
);
--> statement-breakpoint
CREATE TABLE "hospital_image" (
	"hospital_id" uuid NOT NULL,
	"media_id" uuid NOT NULL,
	"sort_order" smallint DEFAULT 0 NOT NULL,
	CONSTRAINT "hospital_image_hospital_id_media_id_pk" PRIMARY KEY("hospital_id","media_id")
);
--> statement-breakpoint
CREATE TABLE "enquiry_attachment" (
	"enquiry_id" uuid NOT NULL,
	"media_id" uuid NOT NULL,
	CONSTRAINT "enquiry_attachment_enquiry_id_media_id_pk" PRIMARY KEY("enquiry_id","media_id")
);
--> statement-breakpoint
ALTER TABLE "city" ADD COLUMN "image_id" uuid;--> statement-breakpoint
ALTER TABLE "doctor" ADD COLUMN "photo_id" uuid;--> statement-breakpoint
ALTER TABLE "hospital" ADD COLUMN "logo_id" uuid;--> statement-breakpoint
ALTER TABLE "hospital" ADD COLUMN "cover_image_id" uuid;--> statement-breakpoint
ALTER TABLE "speciality" ADD COLUMN "image_id" uuid;--> statement-breakpoint
ALTER TABLE "treatment" ADD COLUMN "image_id" uuid;--> statement-breakpoint
ALTER TABLE "blog_post" ADD COLUMN "cover_image_id" uuid;--> statement-breakpoint
ALTER TABLE "testimonial" ADD COLUMN "photo_id" uuid;--> statement-breakpoint
ALTER TABLE "media" ADD CONSTRAINT "media_uploaded_by_id_user_id_fk" FOREIGN KEY ("uploaded_by_id") REFERENCES "public"."user"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital_image" ADD CONSTRAINT "hospital_image_hospital_id_hospital_id_fk" FOREIGN KEY ("hospital_id") REFERENCES "public"."hospital"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital_image" ADD CONSTRAINT "hospital_image_media_id_media_id_fk" FOREIGN KEY ("media_id") REFERENCES "public"."media"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "enquiry_attachment" ADD CONSTRAINT "enquiry_attachment_enquiry_id_enquiry_id_fk" FOREIGN KEY ("enquiry_id") REFERENCES "public"."enquiry"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "enquiry_attachment" ADD CONSTRAINT "enquiry_attachment_media_id_media_id_fk" FOREIGN KEY ("media_id") REFERENCES "public"."media"("id") ON DELETE restrict ON UPDATE no action;--> statement-breakpoint
CREATE UNIQUE INDEX "media_visibility_key_idx" ON "media" USING btree ("visibility","key");--> statement-breakpoint
CREATE INDEX "hospital_image_media_idx" ON "hospital_image" USING btree ("media_id");--> statement-breakpoint
CREATE INDEX "enquiry_attachment_media_idx" ON "enquiry_attachment" USING btree ("media_id");--> statement-breakpoint
ALTER TABLE "city" ADD CONSTRAINT "city_image_id_media_id_fk" FOREIGN KEY ("image_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "doctor" ADD CONSTRAINT "doctor_photo_id_media_id_fk" FOREIGN KEY ("photo_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital" ADD CONSTRAINT "hospital_logo_id_media_id_fk" FOREIGN KEY ("logo_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital" ADD CONSTRAINT "hospital_cover_image_id_media_id_fk" FOREIGN KEY ("cover_image_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "speciality" ADD CONSTRAINT "speciality_image_id_media_id_fk" FOREIGN KEY ("image_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "treatment" ADD CONSTRAINT "treatment_image_id_media_id_fk" FOREIGN KEY ("image_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "blog_post" ADD CONSTRAINT "blog_post_cover_image_id_media_id_fk" FOREIGN KEY ("cover_image_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "testimonial" ADD CONSTRAINT "testimonial_photo_id_media_id_fk" FOREIGN KEY ("photo_id") REFERENCES "public"."media"("id") ON DELETE set null ON UPDATE no action;