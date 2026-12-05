CREATE TYPE "public"."publish_status" AS ENUM('draft', 'published', 'archived');--> statement-breakpoint
CREATE TABLE "city" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"name" text NOT NULL,
	"slug" text NOT NULL,
	"state" text NOT NULL,
	"country_code" char(2) DEFAULT 'IN' NOT NULL,
	"summary" text,
	"content" jsonb,
	"content_html" text,
	"meta_title" text,
	"meta_description" text,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"published_at" timestamp with time zone,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	CONSTRAINT "city_slug_unique" UNIQUE("slug"),
	CONSTRAINT "city_slug_format" CHECK ("city"."slug" ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);
--> statement-breakpoint
CREATE TABLE "doctor" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"name" text NOT NULL,
	"slug" text NOT NULL,
	"designation" text,
	"qualifications" text,
	"experience_years" smallint,
	"languages" text[] DEFAULT '{}'::text[] NOT NULL,
	"summary" text,
	"featured" boolean DEFAULT false NOT NULL,
	"content" jsonb,
	"content_html" text,
	"meta_title" text,
	"meta_description" text,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"published_at" timestamp with time zone,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"search" "tsvector" GENERATED ALWAYS AS (setweight(to_tsvector('english', coalesce("doctor"."name", '')), 'A') || setweight(to_tsvector('english', coalesce("doctor"."summary", '')), 'B')) STORED NOT NULL,
	CONSTRAINT "doctor_slug_unique" UNIQUE("slug"),
	CONSTRAINT "doctor_slug_format" CHECK ("doctor"."slug" ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);
--> statement-breakpoint
CREATE TABLE "doctor_hospital" (
	"doctor_id" uuid NOT NULL,
	"hospital_id" uuid NOT NULL,
	"is_primary" boolean DEFAULT false NOT NULL,
	CONSTRAINT "doctor_hospital_doctor_id_hospital_id_pk" PRIMARY KEY("doctor_id","hospital_id")
);
--> statement-breakpoint
CREATE TABLE "doctor_speciality" (
	"doctor_id" uuid NOT NULL,
	"speciality_id" uuid NOT NULL,
	CONSTRAINT "doctor_speciality_doctor_id_speciality_id_pk" PRIMARY KEY("doctor_id","speciality_id")
);
--> statement-breakpoint
CREATE TABLE "hospital" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"city_id" uuid NOT NULL,
	"name" text NOT NULL,
	"slug" text NOT NULL,
	"address" text,
	"established_year" smallint,
	"bed_count" smallint,
	"accreditations" text[] DEFAULT '{}'::text[] NOT NULL,
	"summary" text,
	"featured" boolean DEFAULT false NOT NULL,
	"content" jsonb,
	"content_html" text,
	"meta_title" text,
	"meta_description" text,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"published_at" timestamp with time zone,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"search" "tsvector" GENERATED ALWAYS AS (setweight(to_tsvector('english', coalesce("hospital"."name", '')), 'A') || setweight(to_tsvector('english', coalesce("hospital"."summary", '')), 'B')) STORED NOT NULL,
	CONSTRAINT "hospital_slug_unique" UNIQUE("slug"),
	CONSTRAINT "hospital_slug_format" CHECK ("hospital"."slug" ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);
--> statement-breakpoint
CREATE TABLE "hospital_speciality" (
	"hospital_id" uuid NOT NULL,
	"speciality_id" uuid NOT NULL,
	CONSTRAINT "hospital_speciality_hospital_id_speciality_id_pk" PRIMARY KEY("hospital_id","speciality_id")
);
--> statement-breakpoint
CREATE TABLE "hospital_treatment" (
	"hospital_id" uuid NOT NULL,
	"treatment_id" uuid NOT NULL,
	CONSTRAINT "hospital_treatment_hospital_id_treatment_id_pk" PRIMARY KEY("hospital_id","treatment_id")
);
--> statement-breakpoint
CREATE TABLE "speciality" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"name" text NOT NULL,
	"slug" text NOT NULL,
	"summary" text,
	"sort_order" smallint DEFAULT 0 NOT NULL,
	"content" jsonb,
	"content_html" text,
	"meta_title" text,
	"meta_description" text,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"published_at" timestamp with time zone,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"search" "tsvector" GENERATED ALWAYS AS (setweight(to_tsvector('english', coalesce("speciality"."name", '')), 'A') || setweight(to_tsvector('english', coalesce("speciality"."summary", '')), 'B')) STORED NOT NULL,
	CONSTRAINT "speciality_slug_unique" UNIQUE("slug"),
	CONSTRAINT "speciality_slug_format" CHECK ("speciality"."slug" ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);
--> statement-breakpoint
CREATE TABLE "treatment" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"speciality_id" uuid NOT NULL,
	"name" text NOT NULL,
	"slug" text NOT NULL,
	"summary" text,
	"hospital_stay_days" smallint,
	"total_stay_days" smallint,
	"content" jsonb,
	"content_html" text,
	"meta_title" text,
	"meta_description" text,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"published_at" timestamp with time zone,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"search" "tsvector" GENERATED ALWAYS AS (setweight(to_tsvector('english', coalesce("treatment"."name", '')), 'A') || setweight(to_tsvector('english', coalesce("treatment"."summary", '')), 'B')) STORED NOT NULL,
	CONSTRAINT "treatment_slug_unique" UNIQUE("slug"),
	CONSTRAINT "treatment_slug_format" CHECK ("treatment"."slug" ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);
--> statement-breakpoint
ALTER TABLE "doctor_hospital" ADD CONSTRAINT "doctor_hospital_doctor_id_doctor_id_fk" FOREIGN KEY ("doctor_id") REFERENCES "public"."doctor"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "doctor_hospital" ADD CONSTRAINT "doctor_hospital_hospital_id_hospital_id_fk" FOREIGN KEY ("hospital_id") REFERENCES "public"."hospital"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "doctor_speciality" ADD CONSTRAINT "doctor_speciality_doctor_id_doctor_id_fk" FOREIGN KEY ("doctor_id") REFERENCES "public"."doctor"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "doctor_speciality" ADD CONSTRAINT "doctor_speciality_speciality_id_speciality_id_fk" FOREIGN KEY ("speciality_id") REFERENCES "public"."speciality"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital" ADD CONSTRAINT "hospital_city_id_city_id_fk" FOREIGN KEY ("city_id") REFERENCES "public"."city"("id") ON DELETE restrict ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital_speciality" ADD CONSTRAINT "hospital_speciality_hospital_id_hospital_id_fk" FOREIGN KEY ("hospital_id") REFERENCES "public"."hospital"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital_speciality" ADD CONSTRAINT "hospital_speciality_speciality_id_speciality_id_fk" FOREIGN KEY ("speciality_id") REFERENCES "public"."speciality"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital_treatment" ADD CONSTRAINT "hospital_treatment_hospital_id_hospital_id_fk" FOREIGN KEY ("hospital_id") REFERENCES "public"."hospital"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "hospital_treatment" ADD CONSTRAINT "hospital_treatment_treatment_id_treatment_id_fk" FOREIGN KEY ("treatment_id") REFERENCES "public"."treatment"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "treatment" ADD CONSTRAINT "treatment_speciality_id_speciality_id_fk" FOREIGN KEY ("speciality_id") REFERENCES "public"."speciality"("id") ON DELETE restrict ON UPDATE no action;--> statement-breakpoint
CREATE INDEX "city_status_idx" ON "city" USING btree ("status");--> statement-breakpoint
CREATE INDEX "doctor_search_idx" ON "doctor" USING gin ("search");--> statement-breakpoint
CREATE INDEX "doctor_hospital_hospital_idx" ON "doctor_hospital" USING btree ("hospital_id");--> statement-breakpoint
CREATE INDEX "doctor_speciality_speciality_idx" ON "doctor_speciality" USING btree ("speciality_id");--> statement-breakpoint
CREATE INDEX "hospital_city_idx" ON "hospital" USING btree ("city_id");--> statement-breakpoint
CREATE INDEX "hospital_search_idx" ON "hospital" USING gin ("search");--> statement-breakpoint
CREATE INDEX "hospital_speciality_speciality_idx" ON "hospital_speciality" USING btree ("speciality_id");--> statement-breakpoint
CREATE INDEX "hospital_treatment_treatment_idx" ON "hospital_treatment" USING btree ("treatment_id");--> statement-breakpoint
CREATE INDEX "speciality_search_idx" ON "speciality" USING gin ("search");--> statement-breakpoint
CREATE INDEX "treatment_speciality_idx" ON "treatment" USING btree ("speciality_id");--> statement-breakpoint
CREATE INDEX "treatment_search_idx" ON "treatment" USING gin ("search");