-- migration: 为离线下载任务表添加 provider 相关字段（请替换为你实际的表名/字段名）
ALTER TABLE downloads ADD COLUMN provider_name TEXT;
ALTER TABLE downloads ADD COLUMN provider_task_id TEXT;