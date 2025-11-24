CREATE TABLE  users (
									 id INT PRIMARY KEY,
									 username TEXT NOT NULL,
									 created_at TIMESTAMP DEFAULT NOW()
	);

INSERT INTO users (id, username) VALUES (1,'admin'), (2,'helga'), (3,'sugar');

CREATE TABLE  prosthesis (
									 id INT PRIMARY KEY,
									 name TEXT NOT NULL,
									type TEXT NOT NULL
);

INSERT INTO prosthesis (id, name, type) VALUES (1,'Left hand', 'Hand'), (2,'Left leg', 'Leg');


CREATE TABLE  prosthesis_to_user (
										  id SERIAL PRIMARY KEY,
										  user_id INT NOT NULL,
										  prosthesis_id INT NOT NULL
);

INSERT INTO prosthesis_to_user (id, user_id, prosthesis_id) VALUES (1,1, 1), (2,2, 2);

CREATE TABLE  prosthesis_metrics (
												  id SERIAL PRIMARY KEY,
												  prosthesis_id INT NOT NULL,
												  user_id INT NOT NULL,
												  metric_timestamp TIMESTAMP DEFAULT NOW(),
												  temperature_celsius REAL NOT NULL,
												  battery_percent REAL NOT NULL
);

INSERT INTO prosthesis_metrics (id, prosthesis_id, user_id, temperature_celsius, battery_percent) VALUES (1,1, 1, 67.0, 99.0 ), (2,2, 2,  88.5, 43.5);