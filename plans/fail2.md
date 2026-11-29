2026/11/29 04:20:09 INFO Using custom database connection pool
2026/11/29 04:20:09 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:21:29 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:21:31 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
2026/11/29 04:21:37 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:21:37 INFO Using custom database connection pool
2026/11/29 04:21:39 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:21:46 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- FAIL: TestPilotThreeWaits (229.76s)
    db_test.go:75: Start approval: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:21:55 INFO migrate version=-1 phase=open elapsed_ms=2252 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:56 INFO migrate version=-1 phase=lock elapsed_ms=615 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:56 INFO migrate version=-1 phase=ensure_table elapsed_ms=451 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:57 INFO migrate version=-1 phase=unlock elapsed_ms=571 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:57 INFO migrate version=-1 phase=lock elapsed_ms=299 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:58 INFO migrate version=-1 phase=version elapsed_ms=621 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:58 INFO migrate version=35 phase=unlock elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:58 INFO migrate version=35 phase=version elapsed_ms=307 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:21:58 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:22:09 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:22:09 INFO Using custom database connection pool
2026/11/29 04:22:09 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:22:15 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:22:17 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
2026/11/29 04:22:23 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:22:23 INFO Using custom database connection pool
2026/11/29 04:22:25 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:22:33 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- FAIL: TestPilotRestartRecovery (46.70s)
    db_test.go:105: Start: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:22:42 INFO migrate version=-1 phase=open elapsed_ms=2416 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:43 INFO migrate version=-1 phase=lock elapsed_ms=623 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:43 INFO migrate version=-1 phase=ensure_table elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:44 INFO migrate version=-1 phase=unlock elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:44 INFO migrate version=-1 phase=lock elapsed_ms=238 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:45 INFO migrate version=-1 phase=version elapsed_ms=579 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:45 INFO migrate version=35 phase=unlock elapsed_ms=305 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:45 INFO migrate version=35 phase=version elapsed_ms=309 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:22:45 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:22:55 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:22:55 INFO Using custom database connection pool
2026/11/29 04:22:56 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:23:02 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:23:04 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: timeout: context already done: context canceled"
2026/11/29 04:23:10 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:23:10 INFO Using custom database connection pool
2026/11/29 04:23:12 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:23:20 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- FAIL: TestPilotRedelivery (46.96s)
    db_test.go:132: Start: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:23:29 INFO migrate version=-1 phase=open elapsed_ms=2268 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:29 INFO migrate version=-1 phase=lock elapsed_ms=530 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:30 INFO migrate version=-1 phase=ensure_table elapsed_ms=580 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:30 INFO migrate version=-1 phase=unlock elapsed_ms=511 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:31 INFO migrate version=-1 phase=lock elapsed_ms=235 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:31 INFO migrate version=-1 phase=version elapsed_ms=583 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:32 INFO migrate version=35 phase=unlock elapsed_ms=306 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:32 INFO migrate version=35 phase=version elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:23:32 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:23:42 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:23:42 INFO Using custom database connection pool
2026/11/29 04:23:43 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:23:48 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:23:49 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 04:23:49 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 04:23:53 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:23:53 INFO Using custom database connection pool
2026/11/29 04:23:55 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:24:02 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- FAIL: TestPilotVersionDraining (42.43s)
    db_test.go:157: Start: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:24:11 INFO migrate version=-1 phase=open elapsed_ms=2280 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:12 INFO migrate version=-1 phase=lock elapsed_ms=479 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:12 INFO migrate version=-1 phase=ensure_table elapsed_ms=618 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:13 INFO migrate version=-1 phase=unlock elapsed_ms=504 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:13 INFO migrate version=-1 phase=lock elapsed_ms=314 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:14 INFO migrate version=-1 phase=version elapsed_ms=612 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:14 INFO migrate version=35 phase=unlock elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:15 INFO migrate version=35 phase=version elapsed_ms=306 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:15 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:24:25 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:24:25 INFO Using custom database connection pool
2026/11/29 04:24:26 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:24:31 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:24:33 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
2026/11/29 04:24:40 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:24:40 INFO Using custom database connection pool
2026/11/29 04:24:42 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:24:49 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:24:52 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
--- FAIL: TestPilotTenantIsolation (46.55s)
    db_test.go:185: Start A: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:24:58 INFO migrate version=-1 phase=open elapsed_ms=2194 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:58 INFO migrate version=-1 phase=lock elapsed_ms=480 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:59 INFO migrate version=-1 phase=ensure_table elapsed_ms=461 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:24:59 INFO migrate version=-1 phase=unlock elapsed_ms=460 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:00 INFO migrate version=-1 phase=lock elapsed_ms=227 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:00 INFO migrate version=-1 phase=version elapsed_ms=577 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:00 INFO migrate version=35 phase=unlock elapsed_ms=305 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:01 INFO migrate version=35 phase=version elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:01 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:25:11 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:25:11 INFO Using custom database connection pool
2026/11/29 04:25:11 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:25:17 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:25:17 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 04:25:17 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 04:25:22 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:25:22 INFO Using custom database connection pool
2026/11/29 04:25:24 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:25:31 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- FAIL: TestPilotTimeoutAndCancel (42.67s)
    db_test.go:225: Start: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:25:41 INFO migrate version=-1 phase=open elapsed_ms=2252 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:41 INFO migrate version=-1 phase=lock elapsed_ms=535 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:42 INFO migrate version=-1 phase=ensure_table elapsed_ms=590 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:42 INFO migrate version=-1 phase=unlock elapsed_ms=615 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:43 INFO migrate version=-1 phase=lock elapsed_ms=306 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:43 INFO migrate version=-1 phase=version elapsed_ms=613 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:43 INFO migrate version=35 phase=unlock elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:44 INFO migrate version=35 phase=version elapsed_ms=298 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:25:44 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:25:54 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:25:54 INFO Using custom database connection pool
2026/11/29 04:25:55 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:26:00 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:26:01 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 04:26:05 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:26:05 INFO Using custom database connection pool
2026/11/29 04:26:07 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:26:15 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:26:33 WARN Exception listing database-backed queues service=queue_runner error="failed to read queues: context canceled"
2026/11/29 04:26:39 INFO migrate version=-1 phase=open elapsed_ms=2149 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:39 INFO migrate version=-1 phase=lock elapsed_ms=511 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:40 INFO migrate version=-1 phase=ensure_table elapsed_ms=512 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:41 INFO migrate version=-1 phase=unlock elapsed_ms=613 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:41 INFO migrate version=-1 phase=lock elapsed_ms=307 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:41 INFO migrate version=-1 phase=version elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:42 INFO migrate version=35 phase=unlock elapsed_ms=307 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:42 INFO migrate version=35 phase=version elapsed_ms=307 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:26:42 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:26:52 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:26:52 INFO Using custom database connection pool
2026/11/29 04:26:52 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:26:58 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:27:00 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
2026/11/29 04:27:06 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:27:06 INFO Using custom database connection pool
2026/11/29 04:27:08 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:27:15 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:27:18 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
--- FAIL: TestPilotConcurrentDoubleCancel (44.53s)
    db_test.go:305: Start: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:27:24 INFO migrate version=-1 phase=open elapsed_ms=2346 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:24 INFO migrate version=-1 phase=lock elapsed_ms=520 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:25 INFO migrate version=-1 phase=ensure_table elapsed_ms=512 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:25 INFO migrate version=-1 phase=unlock elapsed_ms=605 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:25 INFO migrate version=-1 phase=lock elapsed_ms=316 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:26 INFO migrate version=-1 phase=version elapsed_ms=612 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:26 INFO migrate version=35 phase=unlock elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:27 INFO migrate version=35 phase=version elapsed_ms=233 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:27:27 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:27:37 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:27:37 INFO Using custom database connection pool
2026/11/29 04:27:37 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:27:43 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:27:43 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 04:27:43 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 04:27:48 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:27:48 INFO Using custom database connection pool
2026/11/29 04:27:50 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:27:59 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- FAIL: TestPilotSignalAfterTimeout (45.15s)
    db_test.go:335: Start: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:28:09 INFO migrate version=-1 phase=open elapsed_ms=2412 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:09 INFO migrate version=-1 phase=lock elapsed_ms=534 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:10 INFO migrate version=-1 phase=ensure_table elapsed_ms=543 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:10 INFO migrate version=-1 phase=unlock elapsed_ms=460 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:11 INFO migrate version=-1 phase=lock elapsed_ms=231 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:11 INFO migrate version=-1 phase=version elapsed_ms=460 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:11 INFO migrate version=35 phase=unlock elapsed_ms=230 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:11 INFO migrate version=35 phase=version elapsed_ms=239 deadline_ms=60000 reusable=true class=ok
2026/11/29 04:28:11 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 04:28:22 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:28:22 INFO Using custom database connection pool
2026/11/29 04:28:22 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:28:27 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 04:28:28 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 04:28:28 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
=== RUN   TestPilotProcessKill
2026/11/29 04:28:33 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 04:28:33 INFO Using custom database connection pool
2026/11/29 04:28:34 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2846589_1795897080_358b799b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 04:28:41 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
    drill_test.go:32: victim start: w1pilot: lock: ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)
2026/11/29 04:28:44 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:44 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:44 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:45 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:45 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:45 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:45 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:46 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:46 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:46 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:46 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:47 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:47 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:47 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:47 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:48 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:48 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:48 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:48 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:49 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:49 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:49 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:49 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:50 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:50 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:50 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:50 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:51 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:51 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:51 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:51 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:52 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:52 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:52 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:52 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:53 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:53 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:53 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:53 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:54 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:54 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:54 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:54 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:55 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:55 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:55 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:55 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:56 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:56 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:56 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:56 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:57 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:57 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:57 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:57 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:58 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:58 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:58 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:58 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:28:59 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:28:59 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:28:59 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:28:59 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:00 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:00 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:00 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:00 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:01 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:01 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:01 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:01 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:02 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:02 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:02 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:02 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:03 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:03 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:03 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:03 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:04 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:04 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:04 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:04 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:05 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:05 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:05 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:05 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:06 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:06 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:06 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:06 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:07 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:07 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:07 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:07 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:08 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:08 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:08 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:08 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:09 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:09 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:09 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:09 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:10 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:10 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:10 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:10 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:11 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:11 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:11 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:11 WARN failed to list schedules for reconciler error="failed to list schedules: closed pool"
2026/11/29 04:29:11 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:12 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:12 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:12 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:12 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:13 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:13 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:13 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:13 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:14 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:14 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:14 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:14 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:15 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:15 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:15 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:15 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:16 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:16 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:16 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:16 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:17 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:17 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:17 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:17 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:18 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:18 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:18 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:18 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:19 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:19 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:19 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:19 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:20 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:20 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:20 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:20 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:21 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:21 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:21 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:21 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:22 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:22 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:22 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:22 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:23 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:23 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:23 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:23 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:24 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:24 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:24 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:24 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:25 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:25 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:25 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:25 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:26 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:26 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:26 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:26 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:27 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:27 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:27 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:27 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:28 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:28 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:28 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:28 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:29 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:29 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:29 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:29 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:30 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:30 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:30 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:30 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:31 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:31 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:31 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:31 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:32 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:32 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:32 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:32 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:33 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:33 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:33 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:33 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:34 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:34 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:34 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:34 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:35 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:35 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:35 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:35 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:36 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:36 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:36 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:36 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:37 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:37 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:37 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:37 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:38 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:38 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:38 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:38 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:39 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:39 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:39 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:39 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:40 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:40 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:40 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:40 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:41 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:41 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:41 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:41 WARN failed to list schedules for reconciler error="failed to list schedules: closed pool"
2026/11/29 04:29:41 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:42 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:42 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:42 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:42 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:43 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:43 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:43 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:43 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:44 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:44 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:44 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:44 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:45 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:45 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:45 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:45 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:46 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:46 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:46 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:46 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:47 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:47 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:47 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:47 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:48 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:48 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:48 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:48 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:49 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:49 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:49 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:49 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:50 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:50 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:50 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:50 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:51 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:51 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:51 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:51 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:52 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:52 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:52 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:52 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:53 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:53 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:53 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:53 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:54 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:54 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:54 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:54 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:55 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:55 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:55 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:55 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:56 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:56 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:56 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:56 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:57 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:57 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:57 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:57 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:58 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:58 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:58 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:58 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:29:59 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:29:59 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:29:59 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:29:59 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:00 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:00 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:00 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:00 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:01 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:01 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:01 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:01 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:02 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:02 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:02 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:02 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:03 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:03 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:03 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:03 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:04 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:04 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:04 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:04 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:05 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:05 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:05 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:05 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:06 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:06 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:06 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:06 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:07 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:07 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:07 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:07 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:08 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:08 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:08 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:08 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:09 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:09 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:09 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:09 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:10 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:10 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:10 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:10 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:11 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:11 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:11 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:11 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:11 WARN failed to list schedules for reconciler error="failed to list schedules: closed pool"
2026/11/29 04:30:12 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:12 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:12 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:12 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:13 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:13 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:13 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:13 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:14 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:14 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:14 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:14 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:15 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:15 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:15 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:15 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:16 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:16 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:16 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:16 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:17 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:17 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:17 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:17 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:18 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:18 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:18 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:18 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:19 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:19 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:19 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:19 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:20 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:20 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:20 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:20 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:21 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:21 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:21 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:21 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:22 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:22 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:22 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:22 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:23 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:23 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:23 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:23 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:24 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:24 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:24 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:24 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:25 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:25 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:25 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:25 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:26 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:26 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:26 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:26 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:27 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:27 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:27 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:27 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:28 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:28 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:28 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:28 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:29 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:29 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:29 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:29 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:30 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:30 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:30 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:30 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:31 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:31 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:31 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:31 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
2026/11/29 04:30:32 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: closed pool"
2026/11/29 04:30:32 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: closed pool"
2026/11/29 04:30:32 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: closed pool"
2026/11/29 04:30:32 WARN Failed to cancel timed-out workflows error="failed to cancel timed-out workflows: closed pool"
--- FAIL: TestPilotProcessKill (149.55s)
    drill_test.go:94: victim never registered (last query err: no rows in result set)
FAIL
FAIL	github.com/PithomLabs/miniapp-studio/w1pilot	752.606s
FAIL
exit status 1
