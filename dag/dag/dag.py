import csv
import os
import tempfile
from datetime import datetime

import clickhouse_connect
import psycopg2
from airflow import DAG
from airflow.operators.python import PythonOperator

# ==== Настройки подключения напрямую ==== #
PG_HOST = "crm-db"  # имя сервиса в docker-compose
PG_PORT = 5432  # внутренний порт контейнера
PG_USER = "myuser"
PG_PASS = "mypassword"
PG_DB = "mydb"

CLICKHOUSE_HOST = "reports-db"
CLICKHOUSE_PORT = 8123
CLICKHOUSE_DB = "analytic"
CLICKHOUSE_USER = "analytic_user"
CLICKHOUSE_PASSWORD = "analytic_password"


def fetch_to_tempfile(**context):
    """Подключаемся к PostgreSQL вручную и сохраняем данные в CSV."""

    conn = psycopg2.connect(
        host=PG_HOST,
        port=PG_PORT,
        user=PG_USER,
        password=PG_PASS,
        dbname=PG_DB
    )
    cursor = conn.cursor()

    cursor.execute("""select temperature_celsius,
							 battery_percent,
							 p.name as prosthesis_name,
							 p.type as prosthesis_type,
							 p.id as prosthesis_id,
							 u.username
					  from prosthesis_metrics
							   join public.prosthesis p on p.id = prosthesis_metrics.prosthesis_id
							   join public.users u on u.id = prosthesis_metrics.user_id;""")
    rows = cursor.fetchall()

    cursor.close()
    conn.close()

    # создаём временный файл
    tmp = tempfile.NamedTemporaryFile(delete=False, suffix=".csv")
    tmp_path = tmp.name

    # сохраняем результат
    with open(tmp_path, "w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f)
        writer.writerow(["metric_timestamp", "temperature_celsius", "battery_percent", "prosthesis_name", "prosthesis_type", "prosthesis_id", "username"])
        writer.writerows(rows)

    return tmp_path


def load_from_tempfile(**context):
    """Загружаем CSV в ClickHouse."""
    tmp_path = context["ti"].xcom_pull(task_ids="fetch_tempfile")

    client = clickhouse_connect.get_client(
        host=CLICKHOUSE_HOST,
        port=CLICKHOUSE_PORT,
        database=CLICKHOUSE_DB,
        username=CLICKHOUSE_USER,
        password=CLICKHOUSE_PASSWORD,
    )

    # # создаём таблицу, если нет
    # client.command("""
	# 			   CREATE TABLE IF NOT EXISTS reports
	# 			   (
	# 				   id
	# 				   UUID
	# 				   DEFAULT
	# 				   generateUUIDv4
	# 			   (
	# 			   ),
	# 				   report_timestamp DateTime DEFAULT NOW
	# 			   (
	# 			   ),
	# 				   username String,
	# 				   prosthesis_id UInt64,
	# 				   prosthesis_name String,
	# 				   prosthesis_type String,
	# 				   temperature_celsius UInt32,
	# 				   battery_percent UInt32,
	# 				   )
	# 				   ENGINE = MergeTree
	# 			   (
	# 			   )
	# 				   ORDER BY id
	# 				   PRIMARY KEY id;
    #                """)

    with open(tmp_path, "r", encoding="utf-8") as f:
        reader = csv.reader(f)
        header = next(reader)           # пропускаем заголовок
        rows = list(reader)

    # вставка в ClickHouse
    client.insert(
        "reports",
        rows,
        column_names=["temperature_celsius", "battery_percent", "prosthesis_name", "prosthesis_type", "prosthesis_id", "username"]
    )


    os.remove(tmp_path)


with DAG(
        "postgres_to_clickhouse_direct",
        start_date=datetime(2024, 1, 1),
        schedule_interval="@daily",
        catchup=False,
) as dag:
    fetch_tempfile = PythonOperator(
        task_id="fetch_tempfile",
        python_callable=fetch_to_tempfile,
    )

    load_clickhouse = PythonOperator(
        task_id="load_clickhouse",
        python_callable=load_from_tempfile,
    )

    fetch_tempfile >> load_clickhouse
