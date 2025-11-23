USE analytic;

CREATE TABLE IF NOT EXISTS reports (
									   id UUID DEFAULT generateUUIDv4(),
									   report_timestamp DateTime DEFAULT NOW(),
									   username String,
									   prosthesis_id UInt64,
									   prosthesis_name String,
									   prosthesis_type String,
									   metric_timestamp DateTime DEFAULT NOW(),
									   temperature_celsius Decimal,
									   battery_percent Decimal,

)
	ENGINE = MergeTree()
	ORDER BY id
	PRIMARY KEY id;

-- INSERT INTO reports (username, age, prosthesis_id, prosthesis_name, prosthesis_type, installed_at,
-- 					 metric_timestamp, temperature_celsius, battery_percent)
-- VALUES (
-- 		   'alex', 34, 1, 'Left hand', 'Hand',
-- 		   '2025-10-01 15:30:00', '2025-10-01 15:30:00',77, 99,
-- 	   );