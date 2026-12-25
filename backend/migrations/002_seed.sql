INSERT INTO materials (id, name, specification, unit) VALUES
(1,'Нержавеющая сталь AISI 304','лист 2×1500×3000 мм','лист'),
(2,'Нержавеющая сталь AISI 316','лист 3×1250×2500 мм','лист'),
(3,'Алюминий АМг3','лист 4×1500×3000 мм','лист'),
(4,'Сталь 09Г2С','лист 8×1500×6000 мм','лист'),
(5,'Медь М1','пруток Ø20 мм','кг'),
(6,'Латунь Л63','лист 2×1000×2000 мм','лист'),
(7,'Кабель ВВГнг-LS','3×2.5 мм², бухта 100 м','бухта'),
(8,'Профильная труба','40×40×3 мм, 6 м','шт.'),
(9,'Крепёж оцинкованный М8','болт DIN 933','упак.'),
(10,'Полиамид PA6','гранулы, натуральный','кг')
ON CONFLICT (id) DO NOTHING;
SELECT setval(pg_get_serial_sequence('materials','id'), GREATEST((SELECT max(id) FROM materials), 1));

INSERT INTO suppliers (id, name, rating) VALUES
(1,'МеталлТрейд',94),(2,'СеверСталь Снаб',88),(3,'ПромРесурс',91),(4,'АльфаМатериалы',86),
(5,'ТехноПоставка',90),(6,'РегионМеталл',83),(7,'Вектор Снаб',89),(8,'УралКомплект',85)
ON CONFLICT (id) DO NOTHING;
SELECT setval(pg_get_serial_sequence('suppliers','id'), GREATEST((SELECT max(id) FROM suppliers), 1));

INSERT INTO offers (material_id, supplier_id, price, quantity, delivery_days, quality_score, status)
SELECT m.id, s.id, 150 + (m.id * 17) + (s.id * 3), 20 + m.id * 2, 1 + ((m.id + s.id) % 9), 78 + ((m.id * 7 + s.id * 3) % 23),
  CASE WHEN ((m.id + s.id) % 4) = 0 THEN 'on_order' ELSE 'available' END
FROM materials m CROSS JOIN suppliers s
WHERE NOT EXISTS (SELECT 1 FROM offers o WHERE o.material_id = m.id AND o.supplier_id = s.id);
