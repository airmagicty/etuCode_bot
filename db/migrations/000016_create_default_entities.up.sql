INSERT INTO organizations (id, name, description)
VALUES (0, 'default', 'default org');

INSERT INTO clusters (id, org_id, name)
VALUES (0, 0, 'default');

INSERT INTO houses (id, addr, location, json_data)
VALUES (0, 'default', ST_SetSRID(ST_MakePoint(0.0, 0.0), 4326), NULL);

INSERT INTO clusters_houses (cluster_id, house_id)
VALUES (0, 0);

INSERT INTO tokens (id, org_id)
VALUES ('00000000-0000-0000-0000-000000000001', 0);