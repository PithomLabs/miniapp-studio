SELECT count(*) FROM studio.pilot_waits;  

-- result: 3

SELECT datname, count(*), state FROM pg_stat_activity
WHERE datname LIKE 'studio\_test\_run\_%' ESCAPE '\'
GROUP BY 1, 2 ORDER BY 1;

-- result: ERROR: aggregate functions are not allowed in GROUP BY (SQLSTATE 42803)

SELECT relname, n_tup_ins + n_tup_upd + n_tup_del AS churn
    FROM pg_stat_user_tables
    WHERE schemaname IN ('studio', 'dbos')
    ORDER BY 1;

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
26	notifications	6
27	operation_outputs	9
28	operators	0
29	pilot_markers	3
30	pilot_waits	6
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
41	workflow_input	3
42	workflow_output	3
43	workflow_schedules	0
44	workflow_status	6

