-- CreateEnum
CREATE TYPE "app_language" AS ENUM ('AR', 'FR');

-- CreateEnum
CREATE TYPE "audit_action" AS ENUM ('PROFILE_CREATED', 'PROFILE_UPDATED', 'ROLE_ASSIGNED', 'ROLE_REVOKED', 'DOC_UPLOADED', 'DOC_VERIFIED', 'ORG_JOINED', 'ORG_LEFT', 'ACCOUNT_SUSPENDED', 'ACCOUNT_ACTIVATED', 'DATA_ANONYMIZED', 'CONSENT_GRANTED', 'CONSENT_REVOKED', 'GDPR_REQUEST');

-- CreateEnum
CREATE TYPE "audit_source" AS ENUM ('MS_USER', 'MS_AUTH', 'MS_AO', 'MS_SOUMISSION', 'SYSTEM', 'IA');

-- CreateEnum
CREATE TYPE "commission_type" AS ENUM ('CIM', 'COE', 'CM');

-- CreateEnum
CREATE TYPE "consent_type" AS ENUM ('DATA_PROCESSING', 'PROFILING', 'THIRD_PARTY_SHARE', 'NEWSLETTER');

-- CreateEnum
CREATE TYPE "delivery_channel" AS ENUM ('IN_APP', 'PUSH', 'SMS', 'EMAIL');

-- CreateEnum
CREATE TYPE "delivery_status" AS ENUM ('PENDING', 'SENT', 'FAILED', 'READ');

-- CreateEnum
CREATE TYPE "device_platform" AS ENUM ('ANDROID', 'WEB');

-- CreateEnum
CREATE TYPE "gdpr_request_status" AS ENUM ('PENDING', 'PROCESSING', 'COMPLETED', 'REJECTED');

-- CreateEnum
CREATE TYPE "gdpr_request_type" AS ENUM ('ACCESS', 'RECTIFICATION', 'ERASURE', 'PORTABILITY', 'OPPOSITION');

-- CreateEnum
CREATE TYPE "notification_status" AS ENUM ('UNREAD', 'READ', 'ARCHIVED');

-- CreateEnum
CREATE TYPE "notification_type" AS ENUM ('NEW_AO', 'Q_REPONSE', 'ATTRIBUTION_PROV', 'ATTRIBUTION_DEF', 'RECOURS_STATUS', 'VISA_DELIVRE', 'DOC_EXPIRE', 'DEADLINE_APPROCHE', 'SYSTEME');

-- CreateEnum
CREATE TYPE "ocr_status" AS ENUM ('PENDING', 'PROCESSING', 'VERIFIED', 'REJECTED', 'EXPIRED');

-- CreateEnum
CREATE TYPE "org_document_type" AS ENUM ('RC', 'NIF_ATTESTATION', 'NIS_ATTESTATION', 'CNAS', 'CASNOS', 'EXTRAIT_ROLE', 'PROBITE', 'BILAN_FINANCIER', 'REF_TECHNIQUE', 'AUTRE');

-- CreateEnum
CREATE TYPE "org_type" AS ENUM ('EPA', 'EPIC', 'MINISTERE', 'WILAYA', 'APC', 'EPE', 'PRIVE', 'START_UP');

-- CreateEnum
CREATE TYPE "permission_action" AS ENUM ('CREATE', 'READ', 'UPDATE', 'DELETE', 'APPROVE', 'SUBMIT', 'EVALUATE', 'SIGN');

-- CreateEnum
CREATE TYPE "reference_type" AS ENUM ('AO', 'MARCHE', 'RECOURS', 'VISA', 'DOCUMENT');

-- CreateEnum
CREATE TYPE "registration_type" AS ENUM ('SELF_REGISTERED', 'ADMIN_CREATED');

-- CreateEnum
CREATE TYPE "system_role" AS ENUM ('SC', 'OE', 'CIM_MEMBER', 'COE_MEMBER', 'CM_MEMBER', 'ADM', 'PUB');

-- CreateEnum
CREATE TYPE "ui_theme" AS ENUM ('LIGHT', 'DARK', 'SYSTEM');

-- CreateEnum
CREATE TYPE "user_document_type" AS ENUM ('CIN', 'PASSEPORT', 'DIPLOME', 'SIGNATURE_ELEC', 'AUTRE');

-- CreateEnum
CREATE TYPE "user_gender" AS ENUM ('MALE', 'FEMALE', 'OTHER');

-- CreateEnum
CREATE TYPE "user_status" AS ENUM ('PENDING_VERIFICATION', 'ACTIVE', 'INACTIVE', 'SUSPENDED');

-- CreateEnum
CREATE TYPE "verification_status" AS ENUM ('PENDING', 'PARTIAL', 'COMPLETE', 'REJECTED');

-- CreateTable
CREATE TABLE "commission_memberships" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "organization_id" UUID,
    "ao_id" UUID,
    "commission_type" "commission_type" NOT NULL,
    "designation_reference" VARCHAR(255),
    "is_president" BOOLEAN NOT NULL DEFAULT false,
    "is_rapporteur" BOOLEAN NOT NULL DEFAULT false,
    "has_crypto_key" BOOLEAN NOT NULL DEFAULT false,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "valid_from" DATE NOT NULL DEFAULT CURRENT_DATE,
    "valid_until" DATE,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "commission_memberships_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "data_consents" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "consent_type" "consent_type" NOT NULL,
    "is_granted" BOOLEAN NOT NULL,
    "legal_basis" TEXT NOT NULL DEFAULT 'Art.7 Loi 18-07',
    "policy_version" VARCHAR(100) NOT NULL,
    "ip_address" INET,
    "user_agent" TEXT,
    "granted_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "revoked_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "data_consents_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "device_tokens" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "token" TEXT NOT NULL,
    "platform" "device_platform" NOT NULL,
    "device_name" VARCHAR(255),
    "device_model" VARCHAR(100),
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "last_used_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "device_tokens_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "gdpr_requests" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "request_type" "gdpr_request_type" NOT NULL,
    "status" "gdpr_request_status" NOT NULL DEFAULT 'PENDING',
    "request_details" TEXT,
    "response_details" TEXT,
    "processed_by" UUID,
    "requested_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deadline_at" TIMESTAMPTZ(6),
    "completed_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "gdpr_requests_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "notification_deliveries" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "notification_id" UUID NOT NULL,
    "channel" "delivery_channel" NOT NULL,
    "status" "delivery_status" NOT NULL DEFAULT 'PENDING',
    "retry_count" INTEGER NOT NULL DEFAULT 0,
    "failure_reason" TEXT,
    "sent_at" TIMESTAMPTZ(6),
    "read_at" TIMESTAMPTZ(6),
    "failed_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "notification_deliveries_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "notification_preferences" (
    "user_id" UUID NOT NULL,
    "notification_type" "notification_type" NOT NULL,
    "in_app_enabled" BOOLEAN NOT NULL DEFAULT true,
    "push_enabled" BOOLEAN NOT NULL DEFAULT true,
    "sms_enabled" BOOLEAN NOT NULL DEFAULT false,
    "email_enabled" BOOLEAN NOT NULL DEFAULT true,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "notification_preferences_pkey" PRIMARY KEY ("user_id","notification_type")
);

-- CreateTable
CREATE TABLE "notifications" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "notification_type" "notification_type" NOT NULL,
    "title" VARCHAR(255) NOT NULL,
    "message" TEXT NOT NULL,
    "metadata" JSONB,
    "reference_id" UUID,
    "reference_type" "reference_type",
    "status" "notification_status" NOT NULL DEFAULT 'UNREAD',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "notifications_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "oe_profile_extension" (
    "user_id" UUID NOT NULL,
    "position_in_company" VARCHAR(100),
    "delegation_authority" BOOLEAN NOT NULL DEFAULT false,
    "delegation_reference" VARCHAR(255),
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "oe_profile_extension_pkey" PRIMARY KEY ("user_id")
);

-- CreateTable
CREATE TABLE "oe_verification" (
    "organization_id" UUID NOT NULL,
    "nif_verified" BOOLEAN NOT NULL DEFAULT false,
    "nis_verified" BOOLEAN NOT NULL DEFAULT false,
    "rc_verified" BOOLEAN NOT NULL DEFAULT false,
    "cnas_compliance" BOOLEAN NOT NULL DEFAULT false,
    "casnos_compliance" BOOLEAN NOT NULL DEFAULT false,
    "extrait_role_valid" BOOLEAN NOT NULL DEFAULT false,
    "government_api_responses" JSONB,
    "overall_status" "verification_status" NOT NULL DEFAULT 'PENDING',
    "verified_by" UUID,
    "last_verified_at" TIMESTAMPTZ(6),
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "oe_verification_pkey" PRIMARY KEY ("organization_id")
);

-- CreateTable
CREATE TABLE "organization_documents" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "organization_id" UUID NOT NULL,
    "document_type" "org_document_type" NOT NULL,
    "file_reference" VARCHAR(255) NOT NULL,
    "original_filename" VARCHAR(255) NOT NULL,
    "file_size_bytes" INTEGER NOT NULL,
    "mime_type" VARCHAR(100) NOT NULL,
    "ocr_status" "ocr_status" NOT NULL DEFAULT 'PENDING',
    "ocr_result" JSONB,
    "issue_date" DATE,
    "expires_at" DATE,
    "is_expired" BOOLEAN NOT NULL DEFAULT false,
    "is_verified" BOOLEAN NOT NULL DEFAULT false,
    "verified_by" UUID,
    "verified_at" TIMESTAMPTZ(6),
    "uploaded_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "organization_documents_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "organizations" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "name" VARCHAR(255) NOT NULL,
    "org_type" "org_type" NOT NULL,
    "nif" VARCHAR(50),
    "nis" VARCHAR(50),
    "rc" VARCHAR(100),
    "address" TEXT,
    "wilaya" VARCHAR(100),
    "phone" VARCHAR(50),
    "official_email" VARCHAR(255),
    "website" VARCHAR(255),
    "is_verified" BOOLEAN NOT NULL DEFAULT false,
    "verified_by" UUID,
    "verified_at" TIMESTAMPTZ(6),
    "govt_api_response" JSONB,
    "is_national" BOOLEAN NOT NULL DEFAULT false,
    "capital_majority_national" BOOLEAN NOT NULL DEFAULT false,
    "is_blacklisted" BOOLEAN NOT NULL DEFAULT false,
    "blacklist_reason" TEXT,
    "blacklisted_by" UUID,
    "blacklisted_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "organizations_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "permissions" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "name" VARCHAR(100) NOT NULL,
    "resource" VARCHAR(100) NOT NULL,
    "action" "permission_action" NOT NULL,
    "description" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "permissions_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "role_permissions" (
    "role_id" UUID NOT NULL,
    "permission_id" UUID NOT NULL,
    "granted_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "role_permissions_pkey" PRIMARY KEY ("role_id","permission_id")
);

-- CreateTable
CREATE TABLE "roles" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "name" "system_role" NOT NULL,
    "description" TEXT,
    "is_system_role" BOOLEAN NOT NULL DEFAULT true,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "roles_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "sc_profile_extension" (
    "user_id" UUID NOT NULL,
    "administrative_grade" VARCHAR(100),
    "delegation_reference" VARCHAR(255),
    "ministry_code" VARCHAR(100),
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "sc_profile_extension_pkey" PRIMARY KEY ("user_id")
);

-- CreateTable
CREATE TABLE "user_audit_log" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "performed_by" UUID NOT NULL,
    "action" "audit_action" NOT NULL,
    "source_service" "audit_source" NOT NULL,
    "ip_address" INET,
    "user_agent" TEXT,
    "old_values" JSONB,
    "new_values" JSONB,
    "change_reason" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "user_audit_log_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "user_documents" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "document_type" "user_document_type" NOT NULL,
    "file_reference" VARCHAR(255) NOT NULL,
    "original_filename" VARCHAR(255) NOT NULL,
    "file_size_bytes" INTEGER NOT NULL,
    "mime_type" VARCHAR(100) NOT NULL,
    "ocr_status" "ocr_status" NOT NULL DEFAULT 'PENDING',
    "ocr_result" JSONB,
    "issue_date" DATE,
    "expires_at" DATE,
    "is_expired" BOOLEAN NOT NULL DEFAULT false,
    "is_verified" BOOLEAN NOT NULL DEFAULT false,
    "verified_by" UUID,
    "verified_at" TIMESTAMPTZ(6),
    "uploaded_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "user_documents_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "user_organizations" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "organization_id" UUID NOT NULL,
    "role_in_org" VARCHAR(50) NOT NULL,
    "is_primary" BOOLEAN NOT NULL DEFAULT false,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "joined_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "left_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "user_organizations_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "user_preferences" (
    "user_id" UUID NOT NULL,
    "language" "app_language" NOT NULL DEFAULT 'FR',
    "timezone" VARCHAR(50) NOT NULL DEFAULT 'Africa/Algiers',
    "ui_theme" "ui_theme" NOT NULL DEFAULT 'SYSTEM',
    "notifications_enabled" BOOLEAN NOT NULL DEFAULT true,
    "extra_preferences" JSONB,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "user_preferences_pkey" PRIMARY KEY ("user_id")
);

-- CreateTable
CREATE TABLE "user_roles" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "role_id" UUID NOT NULL,
    "assigned_by" UUID NOT NULL,
    "organization_id" UUID,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "assignment_reason" TEXT,
    "assigned_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "expires_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "user_roles_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "users" (
    "id" UUID NOT NULL,
    "first_name" VARCHAR(50) NOT NULL,
    "last_name" VARCHAR(50) NOT NULL,
    "phone_number" VARCHAR(20),
    "gender" "user_gender",
    "date_of_birth" DATE,
    "wilaya" VARCHAR(100),
    "address" TEXT,
    "avatar_url" VARCHAR(255),
    "status" "user_status" NOT NULL DEFAULT 'PENDING_VERIFICATION',
    "is_verified" BOOLEAN NOT NULL DEFAULT false,
    "is_anonymized" BOOLEAN NOT NULL DEFAULT false,
    "anonymized_at" TIMESTAMPTZ(6),
    "last_active_at" TIMESTAMPTZ(6),
    "registration_type" "registration_type" NOT NULL,
    "created_by_admin" UUID,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ(6),

    CONSTRAINT "users_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE INDEX "idx_commission_active" ON "commission_memberships"("user_id", "commission_type") WHERE (is_active = true);

-- CreateIndex
CREATE INDEX "idx_commission_ao_id" ON "commission_memberships"("ao_id") WHERE (ao_id IS NOT NULL);

-- CreateIndex
CREATE INDEX "idx_commission_ao_type" ON "commission_memberships"("ao_id", "commission_type") WHERE ((ao_id IS NOT NULL) AND (is_active = true));

-- CreateIndex
CREATE INDEX "idx_commission_type" ON "commission_memberships"("commission_type");

-- CreateIndex
CREATE INDEX "idx_commission_user_id" ON "commission_memberships"("user_id");

-- CreateIndex
CREATE UNIQUE INDEX "uq_user_commission_ao" ON "commission_memberships"("user_id", "commission_type", "ao_id");

-- CreateIndex
CREATE INDEX "idx_consents_active" ON "data_consents"("user_id", "consent_type", "granted_at" DESC) WHERE (revoked_at IS NULL);

-- CreateIndex
CREATE INDEX "idx_consents_type" ON "data_consents"("user_id", "consent_type");

-- CreateIndex
CREATE INDEX "idx_consents_user_id" ON "data_consents"("user_id");

-- CreateIndex
CREATE UNIQUE INDEX "device_tokens_token_key" ON "device_tokens"("token");

-- CreateIndex
CREATE INDEX "idx_device_tokens_active" ON "device_tokens"("user_id") WHERE (is_active = true);

-- CreateIndex
CREATE INDEX "idx_device_tokens_user_id" ON "device_tokens"("user_id");

-- CreateIndex
CREATE INDEX "idx_gdpr_deadline" ON "gdpr_requests"("deadline_at") WHERE (status = ANY (ARRAY['PENDING'::gdpr_request_status, 'PROCESSING'::gdpr_request_status]));

-- CreateIndex
CREATE INDEX "idx_gdpr_status" ON "gdpr_requests"("status");

-- CreateIndex
CREATE INDEX "idx_gdpr_user_id" ON "gdpr_requests"("user_id");

-- CreateIndex
CREATE INDEX "idx_deliveries_notification_id" ON "notification_deliveries"("notification_id");

-- CreateIndex
CREATE INDEX "idx_deliveries_retry" ON "notification_deliveries"("status", "retry_count") WHERE (status = 'FAILED'::delivery_status);

-- CreateIndex
CREATE INDEX "idx_deliveries_status" ON "notification_deliveries"("status");

-- CreateIndex
CREATE UNIQUE INDEX "uq_notification_channel" ON "notification_deliveries"("notification_id", "channel");

-- CreateIndex
CREATE INDEX "idx_notifications_created" ON "notifications"("created_at" DESC);

-- CreateIndex
CREATE INDEX "idx_notifications_status" ON "notifications"("user_id", "status");

-- CreateIndex
CREATE INDEX "idx_notifications_type" ON "notifications"("notification_type");

-- CreateIndex
CREATE INDEX "idx_notifications_unread" ON "notifications"("user_id", "created_at" DESC) WHERE (status = 'UNREAD'::notification_status);

-- CreateIndex
CREATE INDEX "idx_notifications_user_id" ON "notifications"("user_id");

-- CreateIndex
CREATE INDEX "idx_oe_verification_status" ON "oe_verification"("overall_status");

-- CreateIndex
CREATE UNIQUE INDEX "organization_documents_file_reference_key" ON "organization_documents"("file_reference");

-- CreateIndex
CREATE INDEX "idx_org_docs_cnas_casnos" ON "organization_documents"("organization_id", "document_type", "is_expired") WHERE (document_type = ANY (ARRAY['CNAS'::org_document_type, 'CASNOS'::org_document_type]));

-- CreateIndex
CREATE INDEX "idx_org_docs_expired" ON "organization_documents"("is_expired") WHERE (is_expired = true);

-- CreateIndex
CREATE INDEX "idx_org_docs_expiry_date" ON "organization_documents"("expires_at") WHERE (expires_at IS NOT NULL);

-- CreateIndex
CREATE INDEX "idx_org_docs_ocr_status" ON "organization_documents"("ocr_status");

-- CreateIndex
CREATE INDEX "idx_org_docs_org_id" ON "organization_documents"("organization_id");

-- CreateIndex
CREATE INDEX "idx_org_docs_type" ON "organization_documents"("organization_id", "document_type");

-- CreateIndex
CREATE UNIQUE INDEX "organizations_nif_key" ON "organizations"("nif");

-- CreateIndex
CREATE UNIQUE INDEX "organizations_nis_key" ON "organizations"("nis");

-- CreateIndex
CREATE INDEX "idx_organizations_eligible" ON "organizations"("id") WHERE ((is_verified = true) AND (is_blacklisted = false));

-- CreateIndex
CREATE INDEX "idx_organizations_is_blacklisted" ON "organizations"("is_blacklisted");

-- CreateIndex
CREATE INDEX "idx_organizations_is_verified" ON "organizations"("is_verified");

-- CreateIndex
CREATE INDEX "idx_organizations_org_type" ON "organizations"("org_type");

-- CreateIndex
CREATE INDEX "idx_organizations_wilaya" ON "organizations"("wilaya");

-- CreateIndex
CREATE UNIQUE INDEX "permissions_name_key" ON "permissions"("name");

-- CreateIndex
CREATE INDEX "idx_role_permissions_permission_id" ON "role_permissions"("permission_id");

-- CreateIndex
CREATE INDEX "idx_role_permissions_role_id" ON "role_permissions"("role_id");

-- CreateIndex
CREATE UNIQUE INDEX "roles_name_key" ON "roles"("name");

-- CreateIndex
CREATE INDEX "idx_audit_action" ON "user_audit_log"("action");

-- CreateIndex
CREATE INDEX "idx_audit_created_at" ON "user_audit_log"("created_at" DESC);

-- CreateIndex
CREATE INDEX "idx_audit_ip" ON "user_audit_log"("ip_address");

-- CreateIndex
CREATE INDEX "idx_audit_performed_by" ON "user_audit_log"("performed_by");

-- CreateIndex
CREATE INDEX "idx_audit_source" ON "user_audit_log"("source_service");

-- CreateIndex
CREATE INDEX "idx_audit_user_id" ON "user_audit_log"("user_id");

-- CreateIndex
CREATE INDEX "idx_audit_user_timeline" ON "user_audit_log"("user_id", "created_at" DESC);

-- CreateIndex
CREATE UNIQUE INDEX "user_documents_file_reference_key" ON "user_documents"("file_reference");

-- CreateIndex
CREATE INDEX "idx_user_docs_expired" ON "user_documents"("is_expired") WHERE (is_expired = true);

-- CreateIndex
CREATE INDEX "idx_user_docs_expiry_date" ON "user_documents"("expires_at") WHERE (expires_at IS NOT NULL);

-- CreateIndex
CREATE INDEX "idx_user_docs_ocr_status" ON "user_documents"("ocr_status");

-- CreateIndex
CREATE INDEX "idx_user_docs_type" ON "user_documents"("user_id", "document_type");

-- CreateIndex
CREATE INDEX "idx_user_docs_user_id" ON "user_documents"("user_id");

-- CreateIndex
CREATE INDEX "idx_user_organizations_active" ON "user_organizations"("user_id", "organization_id") WHERE (is_active = true);

-- CreateIndex
CREATE INDEX "idx_user_organizations_org_id" ON "user_organizations"("organization_id");

-- CreateIndex
CREATE INDEX "idx_user_organizations_user_id" ON "user_organizations"("user_id");

-- CreateIndex
CREATE UNIQUE INDEX "uq_user_primary_org" ON "user_organizations"("user_id", "is_primary");

-- CreateIndex
CREATE INDEX "idx_user_roles_active" ON "user_roles"("user_id") WHERE (is_active = true);

-- CreateIndex
CREATE INDEX "idx_user_roles_expiry" ON "user_roles"("expires_at") WHERE (expires_at IS NOT NULL);

-- CreateIndex
CREATE INDEX "idx_user_roles_role_id" ON "user_roles"("role_id");

-- CreateIndex
CREATE INDEX "idx_user_roles_user_id" ON "user_roles"("user_id");

-- CreateIndex
CREATE UNIQUE INDEX "uq_user_role_org" ON "user_roles"("user_id", "role_id", "organization_id");

-- CreateIndex
CREATE INDEX "idx_users_active" ON "users"("id") WHERE ((deleted_at IS NULL) AND (status = 'ACTIVE'::user_status));

-- CreateIndex
CREATE INDEX "idx_users_deleted_at" ON "users"("deleted_at") WHERE (deleted_at IS NULL);

-- CreateIndex
CREATE INDEX "idx_users_is_verified" ON "users"("is_verified");

-- CreateIndex
CREATE INDEX "idx_users_registration" ON "users"("registration_type");

-- CreateIndex
CREATE INDEX "idx_users_status" ON "users"("status");

-- AddForeignKey
ALTER TABLE "commission_memberships" ADD CONSTRAINT "commission_memberships_organization_id_fkey" FOREIGN KEY ("organization_id") REFERENCES "organizations"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "commission_memberships" ADD CONSTRAINT "commission_memberships_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "data_consents" ADD CONSTRAINT "data_consents_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE RESTRICT ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "device_tokens" ADD CONSTRAINT "device_tokens_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "gdpr_requests" ADD CONSTRAINT "gdpr_requests_processed_by_fkey" FOREIGN KEY ("processed_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "gdpr_requests" ADD CONSTRAINT "gdpr_requests_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE RESTRICT ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "notification_deliveries" ADD CONSTRAINT "notification_deliveries_notification_id_fkey" FOREIGN KEY ("notification_id") REFERENCES "notifications"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "notification_preferences" ADD CONSTRAINT "notification_preferences_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "notifications" ADD CONSTRAINT "notifications_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "oe_profile_extension" ADD CONSTRAINT "oe_profile_extension_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "oe_verification" ADD CONSTRAINT "oe_verification_organization_id_fkey" FOREIGN KEY ("organization_id") REFERENCES "organizations"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "oe_verification" ADD CONSTRAINT "oe_verification_verified_by_fkey" FOREIGN KEY ("verified_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "organization_documents" ADD CONSTRAINT "organization_documents_organization_id_fkey" FOREIGN KEY ("organization_id") REFERENCES "organizations"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "organization_documents" ADD CONSTRAINT "organization_documents_verified_by_fkey" FOREIGN KEY ("verified_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "organizations" ADD CONSTRAINT "organizations_blacklisted_by_fkey" FOREIGN KEY ("blacklisted_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "organizations" ADD CONSTRAINT "organizations_verified_by_fkey" FOREIGN KEY ("verified_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "role_permissions" ADD CONSTRAINT "role_permissions_permission_id_fkey" FOREIGN KEY ("permission_id") REFERENCES "permissions"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "role_permissions" ADD CONSTRAINT "role_permissions_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "roles"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "sc_profile_extension" ADD CONSTRAINT "sc_profile_extension_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_audit_log" ADD CONSTRAINT "user_audit_log_performed_by_fkey" FOREIGN KEY ("performed_by") REFERENCES "users"("id") ON DELETE RESTRICT ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_audit_log" ADD CONSTRAINT "user_audit_log_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE RESTRICT ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_documents" ADD CONSTRAINT "user_documents_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_documents" ADD CONSTRAINT "user_documents_verified_by_fkey" FOREIGN KEY ("verified_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_organizations" ADD CONSTRAINT "user_organizations_organization_id_fkey" FOREIGN KEY ("organization_id") REFERENCES "organizations"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_organizations" ADD CONSTRAINT "user_organizations_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_preferences" ADD CONSTRAINT "user_preferences_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_roles" ADD CONSTRAINT "user_roles_assigned_by_fkey" FOREIGN KEY ("assigned_by") REFERENCES "users"("id") ON DELETE RESTRICT ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_roles" ADD CONSTRAINT "user_roles_organization_id_fkey" FOREIGN KEY ("organization_id") REFERENCES "organizations"("id") ON DELETE SET NULL ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_roles" ADD CONSTRAINT "user_roles_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "roles"("id") ON DELETE RESTRICT ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "user_roles" ADD CONSTRAINT "user_roles_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE NO ACTION;

-- AddForeignKey
ALTER TABLE "users" ADD CONSTRAINT "users_created_by_admin_fkey" FOREIGN KEY ("created_by_admin") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE NO ACTION;
