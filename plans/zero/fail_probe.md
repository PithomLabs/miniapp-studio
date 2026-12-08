    SELECT datname FROM pg_database WHERE datname LIKE 'studio_test_run_%' ESCAPE ''
    ORDER BY oid DESC LIMIT 1;

    -- 2. connections by state (any database)
    SELECT datname, count(*), state FROM pg_stat_activity
    WHERE datname LIKE 'studio_test_run_%' ESCAPE ''
    GROUP BY 1, 2 ORDER BY 1;


    SELECT relname, n_tup_ins + n_tup_upd + n_tup_del AS churn
    FROM pg_stat_user_tables
    WHERE schemaname IN ('studio', 'dbos')
    ORDER BY 1;


#	relname	churn
1	app_specs	0
2	apps	0
3	builds	0
4	commands	0
5	conversations	0
6	deployments	0
7	events	0
8	messages	0
9	operators	0
10	questions	0
11	runs	0
12	sessions	0
13	turns	0



    SELECT relname, n_tup_ins + n_tup_upd + n_tup_del AS churn
    FROM pg_stat_user_tables
    WHERE schemaname IN ('studio', 'dbos')
    ORDER BY 1;

	relname	churn
1	app_specs	0
2	approvals	0
3	apps	0
4	artifact_blobs	0
5	artifact_test_runs	0
6	artifact_verifications	0
7	artifacts	0
8	attestations	0
9	automations	0
10	broker_credentials	0
11	broker_leases	0
12	builds	0
13	capability_snapshots	0
14	checkpoints	0
15	commands	0
16	conversation_stream	0
17	conversations	0
18	dbos_migrations	6
19	deployments	0
20	event_dispatch_kv	0
21	events	0
22	invitations	0
23	messages	0
24	notifications	0
25	operation_outputs	0
26	operators	0
27	pilot_markers	0
28	pilot_waits	0
29	questions	0
30	runs	0
31	sessions	0
32	sprite_lifecycle_receipts	0
33	streams	0
34	turns	0
35	workflow_events	0
36	workflow_events_history	0
37	workflow_status	0


after 60s

#	relname	churn
1	app_specs	0
2	application_versions	1
3	approvals	0
4	apps	0
5	artifact_blobs	0
6	artifact_test_runs	0
7	artifact_verifications	0
8	artifacts	0
9	attestations	0
10	automations	0
11	broker_credentials	0
12	broker_leases	0
13	builds	0
14	capability_snapshots	0
15	checkpoints	0
16	commands	0
17	conversation_stream	0
18	conversations	0
19	dbos_migrations	78
20	dbos_transaction_completion_migrations	1
21	deployments	0
22	event_dispatch_kv	0
23	events	0
24	invitations	0
25	messages	0
26	notifications	0
27	operation_outputs	0
28	operators	0
29	pilot_markers	0
30	pilot_waits	1
31	questions	0
32	queues	0
33	runs	0
34	sessions	0
35	sprite_lifecycle_receipts	0
36	streams	0
37	transaction_completion	0
38	turns	0
39	workflow_events	0
40	workflow_events_history	0
41	workflow_input	1
42	workflow_output	0
43	workflow_schedules	0
44	workflow_status	1


ps -o pid,rss,etime -p "$(pgrep -f 'w1pilot\.test' | paste -sd,)"
    PID   RSS     ELAPSED
2863908 27836       04:37
