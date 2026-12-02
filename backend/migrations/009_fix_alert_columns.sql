-- 补齐 alerts.severity 与 alert_rules.threshold_value
-- 这两个列在 004 中遗漏，但仓储层与种子数据都在用，缺了会导致告警相关接口 500
ALTER TABLE alerts       ADD COLUMN IF NOT EXISTS severity        VARCHAR(16)   DEFAULT 'warning';
ALTER TABLE alert_rules  ADD COLUMN IF NOT EXISTS threshold_value NUMERIC(16,4) DEFAULT 0;

UPDATE alerts      SET severity = 'warning' WHERE severity IS NULL;
UPDATE alert_rules SET threshold_value = 0  WHERE threshold_value IS NULL;
