-- Create "inits" table
CREATE TABLE "public"."inits" (
  "id" serial NOT NULL,
  "ts" timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY ("id")
);
