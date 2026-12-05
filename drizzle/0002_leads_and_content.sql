CREATE TYPE "public"."enquiry_source" AS ENUM('website', 'whatsapp', 'phone', 'email', 'referral');--> statement-breakpoint
CREATE TYPE "public"."enquiry_status" AS ENUM('new', 'contacted', 'reports_received', 'opinions_shared', 'travel_planned', 'in_treatment', 'completed', 'lost', 'spam');--> statement-breakpoint
CREATE TABLE "enquiry" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"number" integer GENERATED ALWAYS AS IDENTITY (sequence name "enquiry_number_seq" INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 START WITH 1001 CACHE 1),
	"full_name" text NOT NULL,
	"email" text NOT NULL,
	"phone" text NOT NULL,
	"whatsapp_available" boolean DEFAULT true NOT NULL,
	"country_code" char(2) NOT NULL,
	"patient_age" smallint,
	"message" text,
	"treatment_id" uuid,
	"hospital_id" uuid,
	"doctor_id" uuid,
	"source" "enquiry_source" DEFAULT 'website' NOT NULL,
	"attribution" jsonb,
	"status" "enquiry_status" DEFAULT 'new' NOT NULL,
	"assigned_to_id" text,
	"lost_reason" text,
	"consent_at" timestamp with time zone NOT NULL,
	"ip_address" "inet",
	"user_agent" text,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	CONSTRAINT "enquiry_number_unique" UNIQUE("number"),
	CONSTRAINT "enquiry_phone_e164" CHECK ("enquiry"."phone" ~ '^\+[1-9][0-9]{6,14}$'),
	CONSTRAINT "enquiry_country_code" CHECK ("enquiry"."country_code" ~ '^[A-Z]{2}$'),
	CONSTRAINT "enquiry_patient_age" CHECK ("enquiry"."patient_age" between 0 and 120)
);
--> statement-breakpoint
CREATE TABLE "enquiry_note" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"enquiry_id" uuid NOT NULL,
	"author_id" text,
	"body" text NOT NULL,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL
);
--> statement-breakpoint
CREATE TABLE "blog_post" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"title" text NOT NULL,
	"slug" text NOT NULL,
	"excerpt" text,
	"speciality_id" uuid,
	"author_id" text,
	"reviewed_by_id" uuid,
	"content" jsonb,
	"content_html" text,
	"meta_title" text,
	"meta_description" text,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"published_at" timestamp with time zone,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"search" "tsvector" GENERATED ALWAYS AS (setweight(to_tsvector('english', coalesce("blog_post"."title", '')), 'A') || setweight(to_tsvector('english', coalesce("blog_post"."excerpt", '')), 'B')) STORED NOT NULL,
	CONSTRAINT "blog_post_slug_unique" UNIQUE("slug"),
	CONSTRAINT "blog_post_slug_format" CHECK ("blog_post"."slug" ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);
--> statement-breakpoint
CREATE TABLE "faq" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"question" text NOT NULL,
	"answer" text NOT NULL,
	"treatment_id" uuid,
	"hospital_id" uuid,
	"speciality_id" uuid,
	"sort_order" smallint DEFAULT 0 NOT NULL,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	CONSTRAINT "faq_single_parent" CHECK (num_nonnulls("faq"."treatment_id", "faq"."hospital_id", "faq"."speciality_id") <= 1)
);
--> statement-breakpoint
CREATE TABLE "testimonial" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"patient_name" text NOT NULL,
	"country_code" char(2),
	"quote" text NOT NULL,
	"rating" smallint,
	"video_url" text,
	"treatment_id" uuid,
	"hospital_id" uuid,
	"has_consent" boolean DEFAULT false NOT NULL,
	"featured" boolean DEFAULT false NOT NULL,
	"sort_order" smallint DEFAULT 0 NOT NULL,
	"status" "publish_status" DEFAULT 'draft' NOT NULL,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	CONSTRAINT "testimonial_rating" CHECK ("testimonial"."rating" between 1 and 5),
	CONSTRAINT "testimonial_consent" CHECK ("testimonial"."status" <> 'published' or "testimonial"."has_consent")
);
--> statement-breakpoint
CREATE TABLE "audit_log" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"actor_id" text,
	"action" text NOT NULL,
	"entity_type" text NOT NULL,
	"entity_id" text NOT NULL,
	"changes" jsonb,
	"ip_address" "inet",
	"created_at" timestamp with time zone DEFAULT now() NOT NULL
);
--> statement-breakpoint
CREATE TABLE "redirect" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"from_path" text NOT NULL,
	"to_path" text NOT NULL,
	"status_code" smallint DEFAULT 301 NOT NULL,
	"hits" integer DEFAULT 0 NOT NULL,
	"last_hit_at" timestamp with time zone,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	CONSTRAINT "redirect_fromPath_unique" UNIQUE("from_path"),
	CONSTRAINT "redirect_from_path" CHECK ("redirect"."from_path" ~ '^/'),
	CONSTRAINT "redirect_not_self" CHECK ("redirect"."from_path" <> "redirect"."to_path"),
	CONSTRAINT "redirect_status_code" CHECK ("redirect"."status_code" in (301, 302, 307, 308))
);
--> statement-breakpoint
ALTER TABLE "enquiry" ADD CONSTRAINT "enquiry_treatment_id_treatment_id_fk" FOREIGN KEY ("treatment_id") REFERENCES "public"."treatment"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "enquiry" ADD CONSTRAINT "enquiry_hospital_id_hospital_id_fk" FOREIGN KEY ("hospital_id") REFERENCES "public"."hospital"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "enquiry" ADD CONSTRAINT "enquiry_doctor_id_doctor_id_fk" FOREIGN KEY ("doctor_id") REFERENCES "public"."doctor"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "enquiry" ADD CONSTRAINT "enquiry_assigned_to_id_user_id_fk" FOREIGN KEY ("assigned_to_id") REFERENCES "public"."user"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "enquiry_note" ADD CONSTRAINT "enquiry_note_enquiry_id_enquiry_id_fk" FOREIGN KEY ("enquiry_id") REFERENCES "public"."enquiry"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "enquiry_note" ADD CONSTRAINT "enquiry_note_author_id_user_id_fk" FOREIGN KEY ("author_id") REFERENCES "public"."user"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "blog_post" ADD CONSTRAINT "blog_post_speciality_id_speciality_id_fk" FOREIGN KEY ("speciality_id") REFERENCES "public"."speciality"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "blog_post" ADD CONSTRAINT "blog_post_author_id_user_id_fk" FOREIGN KEY ("author_id") REFERENCES "public"."user"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "blog_post" ADD CONSTRAINT "blog_post_reviewed_by_id_doctor_id_fk" FOREIGN KEY ("reviewed_by_id") REFERENCES "public"."doctor"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "faq" ADD CONSTRAINT "faq_treatment_id_treatment_id_fk" FOREIGN KEY ("treatment_id") REFERENCES "public"."treatment"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "faq" ADD CONSTRAINT "faq_hospital_id_hospital_id_fk" FOREIGN KEY ("hospital_id") REFERENCES "public"."hospital"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "faq" ADD CONSTRAINT "faq_speciality_id_speciality_id_fk" FOREIGN KEY ("speciality_id") REFERENCES "public"."speciality"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "testimonial" ADD CONSTRAINT "testimonial_treatment_id_treatment_id_fk" FOREIGN KEY ("treatment_id") REFERENCES "public"."treatment"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "testimonial" ADD CONSTRAINT "testimonial_hospital_id_hospital_id_fk" FOREIGN KEY ("hospital_id") REFERENCES "public"."hospital"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "audit_log" ADD CONSTRAINT "audit_log_actor_id_user_id_fk" FOREIGN KEY ("actor_id") REFERENCES "public"."user"("id") ON DELETE set null ON UPDATE no action;--> statement-breakpoint
CREATE INDEX "enquiry_status_created_idx" ON "enquiry" USING btree ("status","created_at" DESC NULLS LAST);--> statement-breakpoint
CREATE INDEX "enquiry_assigned_to_idx" ON "enquiry" USING btree ("assigned_to_id");--> statement-breakpoint
CREATE INDEX "enquiry_email_idx" ON "enquiry" USING btree ("email");--> statement-breakpoint
CREATE INDEX "enquiry_phone_idx" ON "enquiry" USING btree ("phone");--> statement-breakpoint
CREATE INDEX "enquiry_treatment_idx" ON "enquiry" USING btree ("treatment_id");--> statement-breakpoint
CREATE INDEX "enquiry_hospital_idx" ON "enquiry" USING btree ("hospital_id");--> statement-breakpoint
CREATE INDEX "enquiry_doctor_idx" ON "enquiry" USING btree ("doctor_id");--> statement-breakpoint
CREATE INDEX "enquiry_note_enquiry_idx" ON "enquiry_note" USING btree ("enquiry_id","created_at");--> statement-breakpoint
CREATE INDEX "blog_post_status_published_idx" ON "blog_post" USING btree ("status","published_at" DESC NULLS LAST);--> statement-breakpoint
CREATE INDEX "blog_post_speciality_idx" ON "blog_post" USING btree ("speciality_id");--> statement-breakpoint
CREATE INDEX "blog_post_search_idx" ON "blog_post" USING gin ("search");--> statement-breakpoint
CREATE INDEX "faq_treatment_idx" ON "faq" USING btree ("treatment_id");--> statement-breakpoint
CREATE INDEX "faq_hospital_idx" ON "faq" USING btree ("hospital_id");--> statement-breakpoint
CREATE INDEX "faq_speciality_idx" ON "faq" USING btree ("speciality_id");--> statement-breakpoint
CREATE INDEX "testimonial_treatment_idx" ON "testimonial" USING btree ("treatment_id");--> statement-breakpoint
CREATE INDEX "testimonial_hospital_idx" ON "testimonial" USING btree ("hospital_id");--> statement-breakpoint
CREATE INDEX "audit_log_entity_idx" ON "audit_log" USING btree ("entity_type","entity_id","created_at" DESC NULLS LAST);--> statement-breakpoint
CREATE INDEX "audit_log_actor_idx" ON "audit_log" USING btree ("actor_id","created_at" DESC NULLS LAST);