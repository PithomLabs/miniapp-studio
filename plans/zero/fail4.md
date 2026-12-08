2026/11/29 06:31:10 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:31:10 INFO Using custom database connection pool
2026/11/29 06:31:10 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:32:29 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:32:31 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to read enqueued workflows: context canceled"
2026/11/29 06:32:31 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:32:31 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:32:38 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:32:38 INFO Using custom database connection pool
2026/11/29 06:32:40 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:32:47 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:33:44 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:33:44 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to begin transaction: context canceled"
--- PASS: TestPilotThreeWaits (287.86s)
=== RUN   TestPilotRestartRecovery
2026/11/29 06:33:50 INFO migrate version=-1 phase=open elapsed_ms=2346 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:50 INFO migrate version=-1 phase=lock elapsed_ms=627 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:51 INFO migrate version=-1 phase=ensure_table elapsed_ms=612 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:51 INFO migrate version=-1 phase=unlock elapsed_ms=604 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:52 INFO migrate version=-1 phase=lock elapsed_ms=314 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:52 INFO migrate version=-1 phase=version elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:53 INFO migrate version=35 phase=unlock elapsed_ms=239 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:53 INFO migrate version=35 phase=version elapsed_ms=272 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:33:53 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:34:03 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:34:03 INFO Using custom database connection pool
2026/11/29 06:34:03 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:34:09 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:34:11 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
2026/11/29 06:34:18 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:34:18 INFO Using custom database connection pool
2026/11/29 06:34:20 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:34:27 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:34:34 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:34:34 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:34:36 INFO Workflow was cancelled. Waiting for cancel function to complete workflow_id=w1-ee32d6968e48c8f17f0013699bb3caf1
2026/11/29 06:34:41 INFO migrate version=-1 phase=open elapsed_ms=2259 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:41 INFO migrate version=-1 phase=lock elapsed_ms=585 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:42 INFO migrate version=-1 phase=ensure_table elapsed_ms=534 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:42 INFO migrate version=-1 phase=unlock elapsed_ms=491 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:42 INFO migrate version=-1 phase=lock elapsed_ms=296 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:43 INFO migrate version=-1 phase=version elapsed_ms=474 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:43 INFO migrate version=35 phase=unlock elapsed_ms=353 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:44 INFO migrate version=35 phase=version elapsed_ms=306 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:34:44 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:34:53 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:34:53 INFO Using custom database connection pool
2026/11/29 06:34:53 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:34:59 INFO Recovered pending workflows count=1
2026/11/29 06:34:59 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:34:59 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:34:59 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:35:04 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:35:04 INFO Using custom database connection pool
2026/11/29 06:35:06 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:35:13 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- PASS: TestPilotRestartRecovery (107.35s)
=== RUN   TestPilotRedelivery
2026/11/29 06:35:37 INFO migrate version=-1 phase=open elapsed_ms=2398 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:38 INFO migrate version=-1 phase=lock elapsed_ms=649 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:38 INFO migrate version=-1 phase=ensure_table elapsed_ms=612 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:39 INFO migrate version=-1 phase=unlock elapsed_ms=615 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:39 INFO migrate version=-1 phase=lock elapsed_ms=233 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:39 INFO migrate version=-1 phase=version elapsed_ms=468 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:40 INFO migrate version=35 phase=unlock elapsed_ms=321 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:40 INFO migrate version=35 phase=version elapsed_ms=306 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:35:40 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:35:50 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:35:50 INFO Using custom database connection pool
2026/11/29 06:35:50 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:35:56 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:35:58 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
2026/11/29 06:36:04 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:36:04 INFO Using custom database connection pool
2026/11/29 06:36:06 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:36:14 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:36:38 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:36:38 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:36:38 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: timeout: context already done: context canceled"
--- PASS: TestPilotRedelivery (66.28s)
=== RUN   TestPilotVersionDraining
2026/11/29 06:36:43 INFO migrate version=-1 phase=open elapsed_ms=2329 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:44 INFO migrate version=-1 phase=lock elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:44 INFO migrate version=-1 phase=ensure_table elapsed_ms=467 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:45 INFO migrate version=-1 phase=unlock elapsed_ms=554 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:45 INFO migrate version=-1 phase=lock elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:46 INFO migrate version=-1 phase=version elapsed_ms=613 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:46 INFO migrate version=35 phase=unlock elapsed_ms=233 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:46 INFO migrate version=35 phase=version elapsed_ms=239 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:36:46 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:36:56 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:36:56 INFO Using custom database connection pool
2026/11/29 06:36:57 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:37:02 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:37:03 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:37:03 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:37:07 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:37:07 INFO Using custom database connection pool
2026/11/29 06:37:09 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:37:16 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:37:27 INFO migrate version=-1 phase=open elapsed_ms=2070 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:28 INFO migrate version=-1 phase=lock elapsed_ms=462 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:28 INFO migrate version=-1 phase=ensure_table elapsed_ms=457 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:29 INFO migrate version=-1 phase=unlock elapsed_ms=459 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:29 INFO migrate version=-1 phase=lock elapsed_ms=230 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:29 INFO migrate version=-1 phase=version elapsed_ms=460 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:30 INFO migrate version=35 phase=unlock elapsed_ms=230 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:30 INFO migrate version=35 phase=version elapsed_ms=230 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:37:30 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:37:39 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:37:39 INFO Using custom database connection pool
2026/11/29 06:37:40 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:37:45 INFO Recovered pending workflows count=1
2026/11/29 06:37:45 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:37:46 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:37:50 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:37:50 INFO Using custom database connection pool
2026/11/29 06:37:52 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:37:59 INFO DBOS launched app_version=miniapp-studio-w1pilot/2.0.0 executor_id=local
2026/11/29 06:37:59 WARN pending workflows under another version; draining worker must stay up family=miniapp-studio-w1pilot serving=miniapp-studio-w1pilot/2.0.0 pending_version=miniapp-studio-w1pilot/1.0.0 count=1
2026/11/29 06:38:17 WARN Workflow outcome was not recorded: the workflow is no longer owned by this execution. Waiting for the recorded outcome workflow_id=w1-f68c9380b52c708960f137aae2ac1b8d
    db_test.go:169: wait lead-4/approval undecided after 1m0s (state registered)
2026/11/29 06:39:09 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
--- FAIL: TestPilotVersionDraining (152.09s)
=== RUN   TestPilotTenantIsolation
2026/11/29 06:39:15 INFO migrate version=-1 phase=open elapsed_ms=2177 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:16 INFO migrate version=-1 phase=lock elapsed_ms=517 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:16 INFO migrate version=-1 phase=ensure_table elapsed_ms=581 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:17 INFO migrate version=-1 phase=unlock elapsed_ms=509 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:17 INFO migrate version=-1 phase=lock elapsed_ms=300 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:18 INFO migrate version=-1 phase=version elapsed_ms=622 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:18 INFO migrate version=35 phase=unlock elapsed_ms=306 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:18 INFO migrate version=35 phase=version elapsed_ms=229 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:39:18 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:39:28 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:39:28 INFO Using custom database connection pool
2026/11/29 06:39:29 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:39:34 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:39:34 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:39:37 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
2026/11/29 06:39:43 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:39:43 INFO Using custom database connection pool
2026/11/29 06:39:45 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:39:51 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:39:52 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:40:20 WARN Recv() context cancelled service=system_database payload=w1-afabb16e68dd16a41a5c6873c6f3eb4d::w1.payment cause="DBOS is shutting down"
2026/11/29 06:40:20 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to read enqueued workflows: context canceled"
2026/11/29 06:40:24 INFO Workflow was cancelled. Waiting for cancel function to complete workflow_id=w1-afabb16e68dd16a41a5c6873c6f3eb4d
--- PASS: TestPilotTenantIsolation (74.26s)
=== RUN   TestPilotTimeoutAndCancel
2026/11/29 06:40:29 INFO migrate version=-1 phase=open elapsed_ms=2150 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:30 INFO migrate version=-1 phase=lock elapsed_ms=511 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:30 INFO migrate version=-1 phase=ensure_table elapsed_ms=534 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:31 INFO migrate version=-1 phase=unlock elapsed_ms=584 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:31 INFO migrate version=-1 phase=lock elapsed_ms=314 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:32 INFO migrate version=-1 phase=version elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:32 INFO migrate version=35 phase=unlock elapsed_ms=307 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:32 INFO migrate version=35 phase=version elapsed_ms=228 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:40:32 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:40:43 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:40:43 INFO Using custom database connection pool
2026/11/29 06:40:43 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:40:48 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:40:49 INFO Recovered pending workflows count=1
2026/11/29 06:40:49 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:40:49 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:40:49 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:40:54 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:40:54 INFO Using custom database connection pool
2026/11/29 06:40:56 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:41:03 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:41:03 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:41:15 WARN Recv() timeout reached service=system_database payload=w1-b9523da1679e9ae9965ca686d8acdbb8::w1.acceptance deadline=2026-11-29T06:41:15.513+08:00
2026/11/29 06:41:34 WARN Workflow outcome was not recorded: the workflow is no longer owned by this execution. Waiting for the recorded outcome workflow_id=w1-bc2bac1f15de6d9a5a81873089676d91
2026/11/29 06:41:36 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:41:36 WARN Recv() context cancelled service=system_database payload=w1-afabb16e68dd16a41a5c6873c6f3eb4d::w1.payment cause="DBOS is shutting down"
2026/11/29 06:41:40 INFO Workflow was cancelled. Waiting for cancel function to complete workflow_id=w1-afabb16e68dd16a41a5c6873c6f3eb4d
--- PASS: TestPilotTimeoutAndCancel (75.67s)
=== RUN   TestDecideStepCoherence
2026/11/29 06:41:45 INFO migrate version=-1 phase=open elapsed_ms=2392 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:46 INFO migrate version=-1 phase=lock elapsed_ms=473 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:46 INFO migrate version=-1 phase=ensure_table elapsed_ms=623 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:47 INFO migrate version=-1 phase=unlock elapsed_ms=465 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:47 INFO migrate version=-1 phase=lock elapsed_ms=250 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:48 INFO migrate version=-1 phase=version elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:48 INFO migrate version=35 phase=unlock elapsed_ms=306 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:48 INFO migrate version=35 phase=version elapsed_ms=308 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:41:48 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:41:59 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:41:59 INFO Using custom database connection pool
2026/11/29 06:41:59 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:42:04 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:42:05 INFO Recovered pending workflows count=1
2026/11/29 06:42:05 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:42:05 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:42:05 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:42:10 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:42:10 INFO Using custom database connection pool
2026/11/29 06:42:12 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:42:19 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:42:19 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:42:28 WARN Recv() timeout reached service=system_database payload=w1-afabb16e68dd16a41a5c6873c6f3eb4d::w1.payment deadline=2026-11-29T06:42:02.604+08:00
2026/11/29 06:42:40 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:42:40 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:42:40 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to read enqueued workflows: context canceled"
--- PASS: TestDecideStepCoherence (61.30s)
=== RUN   TestPilotConcurrentDoubleCancel
2026/11/29 06:42:47 INFO migrate version=-1 phase=open elapsed_ms=2333 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:47 INFO migrate version=-1 phase=lock elapsed_ms=475 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:48 INFO migrate version=-1 phase=ensure_table elapsed_ms=650 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:48 INFO migrate version=-1 phase=unlock elapsed_ms=614 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:49 INFO migrate version=-1 phase=lock elapsed_ms=307 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:49 INFO migrate version=-1 phase=version elapsed_ms=613 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:49 INFO migrate version=35 phase=unlock elapsed_ms=233 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:50 INFO migrate version=35 phase=version elapsed_ms=239 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:42:50 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:42:59 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:42:59 INFO Using custom database connection pool
2026/11/29 06:43:00 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:43:05 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:43:05 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:43:06 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:43:06 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:43:10 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:43:10 INFO Using custom database connection pool
2026/11/29 06:43:12 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:43:19 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:43:20 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:43:33 WARN Workflow outcome was not recorded: the workflow is no longer owned by this execution. Waiting for the recorded outcome workflow_id=w1-ca6ef94650d39e33dd731cc094b1f19c
--- PASS: TestPilotConcurrentDoubleCancel (56.44s)
=== RUN   TestPilotSignalAfterTimeout
2026/11/29 06:43:43 INFO migrate version=-1 phase=open elapsed_ms=2354 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:44 INFO migrate version=-1 phase=lock elapsed_ms=541 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:44 INFO migrate version=-1 phase=ensure_table elapsed_ms=509 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:45 INFO migrate version=-1 phase=unlock elapsed_ms=479 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:45 INFO migrate version=-1 phase=lock elapsed_ms=312 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:45 INFO migrate version=-1 phase=version elapsed_ms=547 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:46 INFO migrate version=35 phase=unlock elapsed_ms=240 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:46 INFO migrate version=35 phase=version elapsed_ms=236 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:43:46 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:43:56 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:43:56 INFO Using custom database connection pool
2026/11/29 06:43:56 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:44:02 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:44:02 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:44:02 WARN Exception transitioning delayed workflows service=queue_runner error="failed to transition delayed workflows: context canceled"
2026/11/29 06:44:02 WARN Exception listing database-backed queues service=queue_runner error="failed to list queues: context canceled"
2026/11/29 06:44:07 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:44:07 INFO Using custom database connection pool
2026/11/29 06:44:09 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:44:16 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:44:16 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:44:27 WARN Recv() timeout reached service=system_database payload=w1-3b763d5366a7b72f585528957434c437::w1.payment deadline=2026-11-29T06:44:27.132+08:00
2026/11/29 06:44:37 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to read enqueued workflows: context canceled"
--- PASS: TestPilotSignalAfterTimeout (60.13s)
=== RUN   TestPilotProcessKill
2026/11/29 06:44:43 INFO migrate version=-1 phase=open elapsed_ms=2380 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:44 INFO migrate version=-1 phase=lock elapsed_ms=587 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:44 INFO migrate version=-1 phase=ensure_table elapsed_ms=472 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:45 INFO migrate version=-1 phase=unlock elapsed_ms=552 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:45 INFO migrate version=-1 phase=lock elapsed_ms=307 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:46 INFO migrate version=-1 phase=version elapsed_ms=542 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:46 INFO migrate version=35 phase=unlock elapsed_ms=275 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:46 INFO migrate version=35 phase=version elapsed_ms=237 deadline_ms=60000 reusable=true class=ok
2026/11/29 06:44:46 INFO migrate version=35 phase=close elapsed_ms=0 deadline_ms=10000 reusable=false class=ok
2026/11/29 06:44:56 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:44:56 INFO Using custom database connection pool
2026/11/29 06:44:57 INFO Connecting to system database database_url="postgresql://neondb_owner:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:45:02 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:45:02 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:45:05 ERROR Error dequeuing workflows from queue service=queue_runner queue_name=_dbos_internal_queue partition_key="" error="failed to query latest application version: failed to get latest application version: context canceled"
=== RUN   TestPilotProcessKill
2026/11/29 06:45:11 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:45:11 INFO Using custom database connection pool
2026/11/29 06:45:13 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:45:19 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:45:20 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
2026/11/29 06:45:25 INFO Initializing DBOS context app_name=miniapp-studio-w1pilot dbos_version=v1.9.0
2026/11/29 06:45:25 INFO Using custom database connection pool
2026/11/29 06:45:26 INFO Connecting to system database database_url="postgresql://studio_app_test:***@ep-summer-heart-bb5ylz53.c-15.us-east-1.aws.neon.tech/studio_test_run_2855997_1795904937_a2ba2e8b?channel_binding=require&sslmode=verify-full" schema=dbos
2026/11/29 06:45:34 WARN Current application version is not the latest current=miniapp-studio-w1pilot/1.0.0 latest=miniapp-studio-w1pilot/2.0.0
2026/11/29 06:45:34 INFO Recovered pending workflows count=1
2026/11/29 06:45:34 INFO DBOS launched app_version=miniapp-studio-w1pilot/1.0.0 executor_id=local
--- PASS: TestPilotProcessKill (78.68s)
FAIL
FAIL	github.com/PithomLabs/miniapp-studio/w1pilot	1020.048s
FAIL
exit status 1
task: Failed to run task "dev:test": exit status 1
