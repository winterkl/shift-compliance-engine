-- =============================================================================
-- Shift Compliance & Exchange Engine - Rollback Schema
-- =============================================================================

DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS log_events CASCADE;
DROP TABLE IF EXISTS log_actions CASCADE;

DROP TABLE IF EXISTS petition_planned_activity_employees CASCADE;
DROP TABLE IF EXISTS petition_planned_activity_events CASCADE;
DROP TABLE IF EXISTS petition_planned_activities CASCADE;
DROP TABLE IF EXISTS petition_correction_schedules CASCADE;
DROP TABLE IF EXISTS petition_exchange_participants CASCADE;
DROP TABLE IF EXISTS petition_exchange_shifts CASCADE;
DROP TABLE IF EXISTS petition_schedule_shifts CASCADE;
DROP TABLE IF EXISTS petition_comment_changes CASCADE;
DROP TABLE IF EXISTS petition_comments CASCADE;
DROP TABLE IF EXISTS petition_changes CASCADE;
DROP TABLE IF EXISTS petition_watchers CASCADE;
DROP TABLE IF EXISTS petition_approvers CASCADE;
DROP TABLE IF EXISTS petitions CASCADE;
DROP TABLE IF EXISTS petition_statuses CASCADE;
DROP TABLE IF EXISTS petition_types CASCADE;

DROP TABLE IF EXISTS tk_project_templates CASCADE;
DROP TABLE IF EXISTS tk_employee_templates CASCADE;
DROP TABLE IF EXISTS tk_template_day_types CASCADE;
DROP TABLE IF EXISTS tk_template_work_balance CASCADE;
DROP TABLE IF EXISTS tk_templates CASCADE;
DROP TABLE IF EXISTS tk_setting_work_balances CASCADE;
DROP TABLE IF EXISTS tk_settings CASCADE;
DROP TABLE IF EXISTS tk_types CASCADE;

DROP TABLE IF EXISTS schedule_shift_day_events CASCADE;
DROP TABLE IF EXISTS schedule_work_shifts CASCADE;
DROP TABLE IF EXISTS schedule_shift_days CASCADE;
DROP TABLE IF EXISTS schedule_shifts CASCADE;
DROP TABLE IF EXISTS schedule_event_types CASCADE;
DROP TABLE IF EXISTS schedule_day_types CASCADE;

DROP TABLE IF EXISTS project_settings_exchanges CASCADE;
DROP TABLE IF EXISTS project_link_exchanges CASCADE;
DROP TABLE IF EXISTS project_limit_exchanges CASCADE;
DROP TABLE IF EXISTS project_employee_role CASCADE;

DROP TABLE IF EXISTS employee_limit_exchanges CASCADE;
DROP TABLE IF EXISTS employees CASCADE;
DROP TABLE IF EXISTS projects CASCADE;
DROP TABLE IF EXISTS project_groups CASCADE;
DROP TABLE IF EXISTS employee_roles CASCADE;
DROP TABLE IF EXISTS employee_posts CASCADE;
DROP TABLE IF EXISTS employee_locations CASCADE;