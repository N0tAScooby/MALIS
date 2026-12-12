-- =============================================================================
-- MALIS dev seed data.
--   docker exec -i postgres psql -U postgres -d MALIS < backend/scripts/seed-dev.sql
---- =============================================================================

BEGIN;

-- =============================================================================
-- Profiles
-- =============================================================================
INSERT INTO profile (organisation, firstname, lastname, telephone, role, isblocked)
SELECT v.organisation, v.firstname, v.lastname, v.telephone, v.role, v.isblocked
FROM (VALUES
  -- part 1: current data
  ('Bereitschaft Musterstadt',             'Anna',    'Schmidt',  '000000100', 'admin',            false),
  ('Bereitschaft Musterstadt',             'Ben',     'Weber',    '000000101', 'hausel',           false),
  ('Bereitschaft Musterstadt',             'Clara',   'Fischer',  '000000102', 'klamottenmeister', false),
  ('Bereitschaft Beispielhausen',              'Daniel',  'Becker',   '000000103',  'user',             false),
  ('Ortsgruppe Testdorf',             'Eva',     'Schulz',   '000000104',  'user',             false),
  ('Bereitschaft Musterstadt',             'Frank',   'Müller',   '000000105', 'user',             true),
  -- part 2: more users
  ('Bereitschaft Nordheim',       'Greta',   'Hofmann',  '000000106','user',             false),
  ('Bereitschaft Nordheim',       'Hannes',  'Wagner',   NULL,          'user',             false),
  ('Wasserwacht Beispielsee',   'Ida',     'Krüger',   '000000107','user',             false),
  ('Bereitschaft Südheim',    'Jonas',   'Zimmermann','000000108','user',            false),
  ('Rettungshundestaffel Musterkreis', 'Katrin',  'Braun',    '000000109','user',             false),
  ('Zentrallager',   'Lukas',   'Hartmann', '000000110','klamottenmeister', false)
) AS v(organisation, firstname, lastname, telephone, role, isblocked)
WHERE NOT EXISTS (
  SELECT 1 FROM profile p
  WHERE p.firstname = v.firstname AND p.lastname = v.lastname AND p.organisation = v.organisation
);

-- Legacy (pre-OIDC) SuperTokens user that has not been linked yet — shows up
-- on the admin "User Linking" page.
INSERT INTO supertokens_all_auth_recipe_users (user_id, recipe_id, time_joined)
SELECT 'seed-legacy-martin', 'emailpassword', 1650000000000
WHERE NOT EXISTS (SELECT 1 FROM supertokens_all_auth_recipe_users WHERE user_id = 'seed-legacy-martin');

INSERT INTO supertokens_emailpassword_users (user_id, email, password_hash, time_joined)
SELECT 'seed-legacy-martin', 'martin.vogel@example.org', '', 1650000000000
WHERE NOT EXISTS (SELECT 1 FROM supertokens_emailpassword_users WHERE user_id = 'seed-legacy-martin');

INSERT INTO profile (supertokens_userid, organisation, firstname, lastname, telephone, role, isblocked)
SELECT 'seed-legacy-martin', 'Bereitschaft Ostheim', 'Martin', 'Vogel', '000000111', 'user', false
WHERE NOT EXISTS (SELECT 1 FROM profile WHERE supertokens_userid = 'seed-legacy-martin');

-- An already deleted (anonymized) user with order history. deleted_at only
-- exists once the backend with the DSGVO migration has started.
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM profile WHERE firstname = 'Gelöschter' AND lastname = 'Nutzer'
                 AND organisation = 'Bereitschaft Westheim') THEN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'profile' AND column_name = 'deleted_at') THEN
      EXECUTE $q$INSERT INTO profile (organisation, firstname, lastname, telephone, role, isblocked, deleted_at)
                 VALUES ('Bereitschaft Westheim', 'Gelöschter', 'Nutzer', NULL, 'user', true, now() - interval '30 days')$q$;
    ELSE
      INSERT INTO profile (organisation, firstname, lastname, telephone, role, isblocked)
      VALUES ('Bereitschaft Westheim', 'Gelöschter', 'Nutzer', NULL, 'user', true);
    END IF;
  END IF;
  -- seeded before the migration existed? backfill deleted_at on a later run
  IF EXISTS (SELECT 1 FROM information_schema.columns
             WHERE table_name = 'profile' AND column_name = 'deleted_at') THEN
    EXECUTE $q$UPDATE profile SET deleted_at = now() - interval '30 days'
               WHERE firstname = 'Gelöschter' AND lastname = 'Nutzer'
                 AND organisation = 'Bereitschaft Westheim' AND deleted_at IS NULL$q$;
  END IF;
END
$$;

-- =============================================================================
-- Burden accounts (Kostenträger)
-- =============================================================================
INSERT INTO burden_account (kst, name, isdeleted)
SELECT v.kst, v.name, v.isdeleted
FROM (VALUES
  (1001, 'Landratsamt Musterkreis',          false),
  (1002, 'Stadt Musterstadt',                false),
  (2001, 'Kreisverwaltung Beispiel',     false),
  (3001, 'Landratsamt Beispielkreis',  false),
  (3002, 'Kreisverband Musterkreis', false),
  (9999, 'Alte Kostenstelle (gelöscht)', true)
) AS v(kst, name, isdeleted)
WHERE NOT EXISTS (SELECT 1 FROM burden_account b WHERE b.kst = v.kst);

-- =============================================================================
-- Items. category 1 = Sanitätsmaterial, 2 = Kleidung
-- =============================================================================
INSERT INTO item (manufacturer_id, deliverer, name, unitsize, amount, wantedamount,
                  isavailablefororder, keywords, isdeleted, category, price, price_updated_at)
SELECT v.manufacturer_id, v.deliverer, v.name, v.unitsize, v.amount, v.wantedamount,
       v.available, v.keywords, v.isdeleted, v.category, v.price,
       CASE WHEN v.price IS NULL THEN NULL ELSE now() END
FROM (VALUES
  -- part 1: current data
  ('Hartmann',         'MedVertrieb GmbH', 'Verbandpäckchen 8cm',     '1 Stück',   120, 200, true,  'verband;erstversorgung', false, 1, 0.45::real),
  ('Lohmann&Rauscher', 'MedVertrieb GmbH', 'Kompressen steril 10x10', '100 Stück',  50, 150, true,  'kompressen;steril',      false, 1, 12.50),
  ('B.Braun',          'MedSupply AG',     'Infusionsbesteck',        '1 Stück',    15,  60, true,  'infusion',               false, 1, NULL),
  ('Dispomed',         'MedSupply AG',     'Einmalspritzen 5ml',      '100 Stück',   0, 100, false, 'spritzen;einweg',        false, 1, 8.08),
  ('Becton',           'MedSupply AG',     'Kanülen 0,8mm',           '100 Stück', 300, 100, false, 'kanülen',                false, 1, NULL),
  ('Workwear',         'TextilLogistik',   'Einwegkittel M',          '1 Stück',    40,  80, true,  'kittel;schutzkleidung',  false, 2, NULL),
  ('Workwear',         'TextilLogistik',   'Schutzkittel L',          '1 Stück',     5,  40, true,  'kittel;schutzkleidung',  false, 2, NULL),
  ('Engelbert',        'TextilLogistik',   'OP-Mütze grün',           '10 Stück',    0,  50, true,  'op-mütze',               false, 2, NULL),
  ('309304',           'Testliefereant',   'TestingTest',             'Testgröße',   3,   2, true,  '',                       false, 1, NULL),
  -- part 2: more Sanitätsmaterial
  ('Ansell',           'MedVertrieb GmbH', 'Nitrilhandschuhe M',      '100 Stück', 480, 300, true,  'handschuhe;einweg;nitril', false, 1, 6.90),
  ('Ansell',           'MedVertrieb GmbH', 'Nitrilhandschuhe L',      '100 Stück',  12, 300, true,  'handschuhe;einweg;nitril', false, 1, 6.90),
  ('Söhngen',          'MedSupply AG',     'Rettungsdecke gold/silber','1 Stück',  250, 150, true,  'rettungsdecke;wärme',    false, 1, 0.79),
  ('Ambu',             'MedSupply AG',     'Beatmungsbeutel Erwachsene','1 Stück',   4,  10, true,  'beatmung;notfall',       false, 1, 89.00),
  ('Hartmann',         'MedVertrieb GmbH', 'Dreiecktuch',             '1 Stück',    80,  60, true,  'verband;dreiecktuch',    false, 1, 1.20),
  ('Leukoplast',       'MedVertrieb GmbH', 'Pflasterrolle 2,5cm',     '1 Rolle',    35,  50, true,  'pflaster;fixierung',     false, 1, 2.35),
  ('Dräger',           'MedSupply AG',     'FFP2-Maske',              '20 Stück',    0,  40, true,  'maske;atemschutz',       false, 1, 9.50),
  ('Hartmann',         'MedVertrieb GmbH', 'Sterillium 500ml',        '1 Flasche',  22,  30, true,  'desinfektion;hände',     false, 1, 7.40),
  ('Alt-Hersteller',   'MedSupply AG',     'Quecksilberthermometer',  '1 Stück',     0,   0, false, 'thermometer;veraltet',   true,  1, NULL),
  -- part 2: more Kleidung
  ('Workwear',         'TextilLogistik',   'Einsatzjacke XL',     '1 Stück',     8,  15, true,  'jacke;einsatzkleidung',  false, 2, 145.00),
  ('Workwear',         'TextilLogistik',   'Einsatzhose 52',      '1 Stück',    10,  15, true,  'hose;einsatzkleidung',   false, 2, 79.00),
  ('Haix',             'TextilLogistik',   'Sicherheitsschuh 43',     '1 Paar',      2,   6, true,  'schuhe;s3',              false, 2, 119.00),
  ('Workwear',         'TextilLogistik',   'Warnweste gelb',          '1 Stück',    60,  40, true,  'warnweste;sichtbarkeit', false, 2, 3.90),
  ('Workwear',         'TextilLogistik',   'Poloshirt M',         '1 Stück',    25,  30, true,  'polo;shirt',             false, 2, NULL)
) AS v(manufacturer_id, deliverer, name, unitsize, amount, wantedamount, available, keywords, isdeleted, category, price)
WHERE NOT EXISTS (
  SELECT 1 FROM item i WHERE i.name = v.name AND i.manufacturer_id = v.manufacturer_id
);

-- =============================================================================
-- Orders. Natural key: comment (unique per seeded order). profile and burden
-- account are resolved by name / kst.
-- =============================================================================
INSERT INTO purchase (date, comment, usage, profileid, isclosed, burden_account_id, category)
SELECT v.date::date, v.comment, v.usage,
       (SELECT p.profileid FROM profile p
         WHERE p.firstname = v.firstname AND p.lastname = v.lastname AND p.organisation = v.organisation),
       v.isclosed,
       (SELECT b.burden_account_id FROM burden_account b WHERE b.kst = v.kst),
       v.category
FROM (VALUES
  -- part 1: current data
  ('2026-06-15', 'Bestellung Katastrophenschutz',  'Übungsbestellung', 'Daniel', 'Becker',  'Bereitschaft Beispielhausen',  false, 1001, 1),
  ('2026-06-20', 'Eilbedürftige Nachbestellung',   'Sanitätsdienst',   'Eva',    'Schulz',  'Ortsgruppe Testdorf', true,  1002, 1),
  ('2026-07-02', 'Klamottenbestellung Q3',         'Kleidung',         'Daniel', 'Becker',  'Bereitschaft Beispielhausen',  false, 1001, 2),
  ('2026-07-05', 'Lagerauffüllung Verbandsstoffe', 'Lager',            'Anna',   'Schmidt', 'Bereitschaft Musterstadt', true,  1002, 1),
  -- part 2
  ('2026-09-03', 'Sanitätsdienst Altstadtfest',    'Sanitätsdienst',  'Greta',  'Hofmann',    'Bereitschaft Nordheim',       false, 3001, 1),
  ('2026-09-12', 'Ausstattung neue Helfer',             'Einkleidung',     'Hannes', 'Wagner',     'Bereitschaft Nordheim',       false, 3002, 2),
  ('2026-10-01', 'Wasserwacht Saisonende Nachfüllung',  'Wachstation',     'Ida',    'Krüger',     'Wasserwacht Beispielsee',   true,  3001, 1),
  ('2026-10-18', 'Rettungshunde Übung Oktober',         'Übung',           'Katrin', 'Braun',      'Rettungshundestaffel Musterkreis', false, 3002, 1),
  ('2026-11-05', 'Rechnungsfertig: Fahrzeugausstattung','RTW-Bestückung',  'Jonas',  'Zimmermann', 'Bereitschaft Südheim',    false, 3001, 1),
  ('2026-11-20', 'Winterkleidung Bereitschaft',         'Einkleidung',     'Daniel', 'Becker',     'Bereitschaft Beispielhausen',              false, 1001, 2),
  ('2026-11-28', 'Bestellung vor Kontolöschung',        'Sanitätsdienst',  'Gelöschter', 'Nutzer', 'Bereitschaft Westheim', true, 3002, 1),
  ('2022-05-10', 'Altbestellung (Legacy-Benutzer)',     'Sanitätsdienst',  'Martin', 'Vogel',      'Bereitschaft Ostheim',  true,  3001, 1)
) AS v(date, comment, usage, firstname, lastname, organisation, isclosed, kst, category)
WHERE NOT EXISTS (SELECT 1 FROM purchase o WHERE o.comment = v.comment);

-- Orders of the logged-in OIDC admin (only once admin@malis.local has logged in).
INSERT INTO purchase (date, comment, usage, profileid, isclosed, burden_account_id, category)
SELECT v.date::date, v.comment, v.usage, i.profileid, false,
       (SELECT b.burden_account_id FROM burden_account b WHERE b.kst = 1001), 1
FROM (VALUES
  ('2026-07-10', 'Meine Beispielbestellung', 'Demo'),
  ('2026-07-23', NULL,                       'test')   -- current data: order without comment
) AS v(date, comment, usage)
JOIN oidc_identity i ON i.email = 'admin@malis.local'
WHERE NOT EXISTS (
  SELECT 1 FROM purchase o
  WHERE o.profileid = i.profileid AND o.usage = v.usage AND o.date = v.date::date
);

-- =============================================================================
-- Order line items: (order comment, item name, amount, price)
-- =============================================================================
INSERT INTO purchaseditem (itemid, orderid, amount, price)
SELECT it.itemid, o.orderid, v.amount, v.price
FROM (VALUES
  -- part 1: current data
  ('Bestellung Katastrophenschutz',  'Verbandpäckchen 8cm',      50, 0.45::real),
  ('Bestellung Katastrophenschutz',  'Kompressen steril 10x10',  30, 12.50),
  ('Bestellung Katastrophenschutz',  'Einmalspritzen 5ml',       20, 8.04),
  ('Eilbedürftige Nachbestellung',   'Infusionsbesteck',         10, 3.20),
  ('Eilbedürftige Nachbestellung',   'Kanülen 0,8mm',           100, 0.09),
  ('Klamottenbestellung Q3',         'Einwegkittel M',           20, 4.50),
  ('Klamottenbestellung Q3',         'Schutzkittel L',            5, 6.00),
  ('Lagerauffüllung Verbandsstoffe', 'Verbandpäckchen 8cm',     100, 0.45),
  -- part 2
  ('Sanitätsdienst Altstadtfest',     'Nitrilhandschuhe M',         4, 6.90),
  ('Sanitätsdienst Altstadtfest',     'Dreiecktuch',               10, 1.20),
  ('Sanitätsdienst Altstadtfest',     'Rettungsdecke gold/silber', 20, 0.79),
  ('Sanitätsdienst Altstadtfest',     'Pflasterrolle 2,5cm',        5, NULL),
  ('Ausstattung neue Helfer',              'Einsatzjacke XL',        2, 145.00),
  ('Ausstattung neue Helfer',              'Einsatzhose 52',         2, 79.00),
  ('Ausstattung neue Helfer',              'Sicherheitsschuh 43',        2, 119.00),
  ('Ausstattung neue Helfer',              'Warnweste gelb',             4, 3.90),
  ('Wasserwacht Saisonende Nachfüllung',   'Rettungsdecke gold/silber', 30, 0.79),
  ('Wasserwacht Saisonende Nachfüllung',   'Sterillium 500ml',           3, 7.40),
  ('Rettungshunde Übung Oktober',          'Verbandpäckchen 8cm',       15, 0.45),
  ('Rettungshunde Übung Oktober',          'Nitrilhandschuhe L',         2, 6.90),
  ('Rettungshunde Übung Oktober',          'FFP2-Maske',                 2, 9.50),
  ('Rechnungsfertig: Fahrzeugausstattung', 'Beatmungsbeutel Erwachsene', 1, 89.00),
  ('Rechnungsfertig: Fahrzeugausstattung', 'Kompressen steril 10x10',    2, 12.50),
  ('Rechnungsfertig: Fahrzeugausstattung', 'Sterillium 500ml',           2, 7.40),
  ('Winterkleidung Bereitschaft',          'Einsatzjacke XL',        3, NULL),
  ('Winterkleidung Bereitschaft',          'Poloshirt M',            6, NULL),
  ('Bestellung vor Kontolöschung',         'Dreiecktuch',                5, 1.20),
  ('Altbestellung (Legacy-Benutzer)',      'Verbandpäckchen 8cm',       25, 0.45),
  ('Meine Beispielbestellung',             'Nitrilhandschuhe M',         2, 6.90),
  ('Meine Beispielbestellung',             'Warnweste gelb',             1, 3.90)
) AS v(comment, item, amount, price)
JOIN purchase o ON o.comment = v.comment
JOIN item it ON it.name = v.item
WHERE NOT EXISTS (
  SELECT 1 FROM purchaseditem pi WHERE pi.orderid = o.orderid AND pi.itemid = it.itemid
);

-- current data: line item of the comment-less admin order (usage 'test')
INSERT INTO purchaseditem (itemid, orderid, amount, price)
SELECT it.itemid, o.orderid, 2, 8.08
FROM purchase o
JOIN oidc_identity i ON i.profileid = o.profileid AND i.email = 'admin@malis.local'
JOIN item it ON it.name = 'Einmalspritzen 5ml'
WHERE o.usage = 'test' AND o.date = '2026-07-23'
  AND NOT EXISTS (SELECT 1 FROM purchaseditem pi WHERE pi.orderid = o.orderid AND pi.itemid = it.itemid);

-- =============================================================================
-- Handouts: (date, admin, customer, order comment, expirationcleanup, comment)
-- Admin/customer as "Firstname Lastname". Expiration cleanups have no order;
-- the admin is also recorded as customer.
-- =============================================================================
INSERT INTO handout (date, profileidadmin, profileidcustomer, orderid, expirationcleanup, comment)
SELECT v.date::date,
       (SELECT p.profileid FROM profile p WHERE p.firstname || ' ' || p.lastname = v.admin  ORDER BY p.profileid LIMIT 1),
       (SELECT p.profileid FROM profile p WHERE p.firstname || ' ' || p.lastname = v.customer ORDER BY p.profileid LIMIT 1),
       (SELECT o.orderid FROM purchase o WHERE o.comment = v.ordercomment),
       v.expirationcleanup, v.comment
FROM (VALUES
  -- part 1: current data
  ('2026-06-16', 'Anna Schmidt',  'Daniel Becker',     'Bestellung Katastrophenschutz',        true,  'Übungshandout Juni'),
  ('2026-06-21', 'Anna Schmidt',  'Eva Schulz',        'Eilbedürftige Nachbestellung',         false, 'Handout Sanitätsdienst'),
  -- part 2
  ('2026-09-05', 'Ben Weber',     'Greta Hofmann',     'Sanitätsdienst Altstadtfest',     false, 'Teilausgabe Altstadtfest'),
  ('2026-10-02', 'Ben Weber',     'Ida Krüger',        'Wasserwacht Saisonende Nachfüllung',   false, 'Ausgabe Wasserwacht komplett'),
  ('2026-11-07', 'Anna Schmidt',  'Jonas Zimmermann',  'Rechnungsfertig: Fahrzeugausstattung', false, 'Ausgabe Fahrzeugausstattung komplett'),
  ('2026-09-15', 'Lukas Hartmann','Hannes Wagner',     'Ausstattung neue Helfer',              false, 'Einkleidung Teil 1'),
  ('2026-11-29', 'Ben Weber',     'Gelöschter Nutzer', 'Bestellung vor Kontolöschung',         false, 'Ausgabe vor Kontolöschung'),
  ('2022-05-12', 'Anna Schmidt',  'Martin Vogel',      'Altbestellung (Legacy-Benutzer)',      false, 'Legacy-Ausgabe 2022'),
  ('2026-11-30', 'Ben Weber',     'Ben Weber',         NULL,                                   true,  'Verfallsbereinigung November')
) AS v(date, admin, customer, ordercomment, expirationcleanup, comment)
WHERE NOT EXISTS (SELECT 1 FROM handout h WHERE h.comment = v.comment);

-- Handout line items: (handout comment, item name, amount)
INSERT INTO handoutitem (itemid, handoutid, amount)
SELECT it.itemid, h.handoutid, v.amount
FROM (VALUES
  -- part 1: current data
  ('Übungshandout Juni',                   'Verbandpäckchen 8cm',        10),
  ('Übungshandout Juni',                   'Kompressen steril 10x10',     5),
  ('Handout Sanitätsdienst',               'Infusionsbesteck',            2),
  -- part 2 (partial vs. complete fulfilment)
  ('Teilausgabe Altstadtfest',             'Nitrilhandschuhe M',          4),
  ('Teilausgabe Altstadtfest',             'Dreiecktuch',                 6),
  ('Ausgabe Wasserwacht komplett',         'Rettungsdecke gold/silber',  30),
  ('Ausgabe Wasserwacht komplett',         'Sterillium 500ml',            3),
  ('Ausgabe Fahrzeugausstattung komplett', 'Beatmungsbeutel Erwachsene',  1),
  ('Ausgabe Fahrzeugausstattung komplett', 'Kompressen steril 10x10',     2),
  ('Ausgabe Fahrzeugausstattung komplett', 'Sterillium 500ml',            2),
  ('Einkleidung Teil 1',                   'Einsatzjacke XL',         2),
  ('Einkleidung Teil 1',                   'Warnweste gelb',              4),
  ('Ausgabe vor Kontolöschung',            'Dreiecktuch',                 5),
  ('Legacy-Ausgabe 2022',                  'Verbandpäckchen 8cm',        25),
  ('Verfallsbereinigung November',         'Sterillium 500ml',            4),
  ('Verfallsbereinigung November',         'Kompressen steril 10x10',     3)
) AS v(comment, item, amount)
JOIN handout h ON h.comment = v.comment
JOIN item it ON it.name = v.item
WHERE NOT EXISTS (
  SELECT 1 FROM handoutitem hi WHERE hi.handoutid = h.handoutid AND hi.itemid = it.itemid
);

-- =============================================================================
-- Email queue: (created days ago, type, subject, to, sent, wont_send, retries)
-- The 120-day-old mail is removed by the 90-day retention job on next start.
-- =============================================================================
INSERT INTO email_queue (created_at, emailtype, subject, sentbyadmin, sentto, html, plain, issent, wont_send, retry_count)
SELECT now() - make_interval(days => v.days_ago), v.emailtype, v.subject,
       (SELECT p.profileid FROM profile p WHERE p.firstname = 'Anna' AND p.lastname = 'Schmidt' ORDER BY p.profileid LIMIT 1),
       v.sentto,
       '<p>' || v.subject || '</p>', v.subject, v.issent, v.wont_send, v.retries
FROM (VALUES
  -- part 1: current data (cron-generated reminder)
  (0,   'ReminderMail', 'Offene Bestellungen',              'admin@malis.local',         true,  false, 0),
  -- part 2
  (2,   'BillingMail',  'Rechnung Zentrallager - Bereitschaft Südheim', 'jonas.zimmermann@example.org', false, false, 0),
  (5,   'BillingMail',  'Rechnung Zentrallager - Wasserwacht Beispielsee', 'kein-postfach@invalid',      false, true,  5),
  (10,  'ReminderMail', 'Offene Bestellungen (Vorwoche)',   'admin@malis.local',         true,  false, 0),
  (120, 'BillingMail',  'Rechnung Zentrallager - Altfall', 'alt@example.org',  true,  false, 0)
) AS v(days_ago, emailtype, subject, sentto, issent, wont_send, retries)
WHERE NOT EXISTS (SELECT 1 FROM email_queue e WHERE e.subject = v.subject);

COMMIT;

-- Summary
SELECT 'profile' AS "table", count(*) FROM profile
UNION ALL SELECT 'item', count(*) FROM item
UNION ALL SELECT 'burden_account', count(*) FROM burden_account
UNION ALL SELECT 'purchase', count(*) FROM purchase
UNION ALL SELECT 'purchaseditem', count(*) FROM purchaseditem
UNION ALL SELECT 'handout', count(*) FROM handout
UNION ALL SELECT 'handoutitem', count(*) FROM handoutitem
UNION ALL SELECT 'email_queue', count(*) FROM email_queue;
