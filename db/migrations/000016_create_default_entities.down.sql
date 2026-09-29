DELETE FROM tokens WHERE id = '00000000-0000-0000-0000-000000000001';
DELETE FROM clusters_houses WHERE cluster_id = 0 AND house_id = 0;
DELETE FROM clusters WHERE id = 0;
DELETE FROM houses WHERE id = 0;
DELETE FROM organizations WHERE id = 0;