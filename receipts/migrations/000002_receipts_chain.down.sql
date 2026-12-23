-- Down migration for 000002_receipts_chain: drops the chain objects.
-- They are owned by this chain (unlike app.* framework objects), so
-- the down migration is a real removal. Dropping the tables removes
-- their policies, RLS flags, and grants with them.
DROP TABLE IF EXISTS studio.receipts_chain;
DROP TABLE IF EXISTS studio.receipts_chain_heads;
