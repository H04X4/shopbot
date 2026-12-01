-- Demo catalog. Prices are in kopecks (1 990 ₽ = 199000).
-- `icon` is a key of the Mini App icon set (webapp/src/components/ProductIcons.tsx),
-- `gradient` is the tile background; set image_url to show a real photo instead.
INSERT INTO categories (slug, title, icon, sort) VALUES
    ('gadgets',     'Гаджеты',     'devices', 10),
    ('accessories', 'Аксессуары',  'watch',   20),
    ('home',        'Для дома',    'home',    30);

INSERT INTO products (category_id, name, subtitle, description, price, old_price, icon, gradient, badge, in_stock, sort) VALUES
    ((SELECT id FROM categories WHERE slug = 'gadgets'),
     'Наушники Air Pro', 'Активное шумоподавление',
     'Полностью беспроводные наушники с адаптивным шумоподавлением, прозрачным режимом и кейсом с беспроводной зарядкой. До 30 часов работы.',
     1299000, 1499000, 'headphones', '{#E8ECF4,#D3DBE8}', 'Хит', TRUE, 10),

    ((SELECT id FROM categories WHERE slug = 'gadgets'),
     'Умная колонка Orb', 'Объёмный звук 360°',
     'Компактная колонка с голосовым ассистентом, мультирум и Wi‑Fi. Звук заполняет всю комнату.',
     749000, 0, 'speaker', '{#EEEAF3,#DCD5E7}', 'Новинка', TRUE, 20),

    ((SELECT id FROM categories WHERE slug = 'gadgets'),
     'Проектор Lumo', 'Full HD, автофокус',
     'Портативный проектор с автофокусом и коррекцией трапеции. Экран до 120 дюймов в любой комнате.',
     2490000, 0, 'projector', '{#E6EEF5,#CEDCE9}', '', TRUE, 30),

    ((SELECT id FROM categories WHERE slug = 'gadgets'),
     'Экшн-камера Drift 4K', 'Стабилизация HyperSmooth',
     'Камера для путешествий и спорта: 4K 60 fps, водонепроницаемый корпус и стабилизация без подвеса.',
     1850000, 0, 'camera', '{#F2EEE7,#E2D9CB}', '', TRUE, 40),

    ((SELECT id FROM categories WHERE slug = 'accessories'),
     'Смарт-часы Pulse S', 'Пульс, сон, SpO₂',
     'Яркий AMOLED-экран, мониторинг сна и здоровья, 100+ режимов тренировок и до 10 дней без подзарядки.',
     1599000, 1999000, 'watch', '{#E5F0EC,#CDE2D9}', '−20%', TRUE, 10),

    ((SELECT id FROM categories WHERE slug = 'accessories'),
     'Зарядная станция 3‑в‑1', 'Телефон, часы, наушники',
     'Магнитная зарядка для трёх устройств одновременно. Алюминиевый корпус, мощность до 15 Вт.',
     499000, 0, 'charger', '{#ECEEF1,#DADEE4}', '', TRUE, 20),

    ((SELECT id FROM categories WHERE slug = 'accessories'),
     'Чехол Folio', 'Натуральная кожа',
     'Тонкий чехол-книжка из мягкой кожи с отделением для карт. Со временем приобретает благородную патину.',
     249000, 0, 'wallet', '{#F3ECE6,#E4D6C8}', '', TRUE, 30),

    ((SELECT id FROM categories WHERE slug = 'accessories'),
     'Кабель USB‑C, 2 м', 'Плетёный, 240 Вт',
     'Прочный кабель в нейлоновой оплётке. Быстрая зарядка ноутбуков и передача данных.',
     99000, 0, 'cable', '{#E6EFF4,#D0E1EB}', '', TRUE, 40),

    ((SELECT id FROM categories WHERE slug = 'home'),
     'Умная лампа Glow', '16 млн цветов',
     'Настраиваемая температура света, сценарии «Утро» и «Вечер», управление голосом и из приложения.',
     329000, 0, 'lamp', '{#F4F0E4,#E6DEC4}', '', TRUE, 10),

    ((SELECT id FROM categories WHERE slug = 'home'),
     'Аромадиффузор Mist', 'Ультразвуковой',
     'Тихий диффузор с мягкой подсветкой и таймером. Работает до 8 часов на одном баке.',
     419000, 0, 'diffuser', '{#E7F0EA,#D1E3D7}', '', TRUE, 20),

    ((SELECT id FROM categories WHERE slug = 'home'),
     'Плед Cloud', 'Мягкий флис, 150×200',
     'Невероятно мягкий и тёплый плед, который не скатывается после стирки.',
     549000, 0, 'textile', '{#ECEAF3,#DAD6E9}', '', TRUE, 30),

    ((SELECT id FROM categories WHERE slug = 'home'),
     'Кофемолка Grind', 'Жернова из керамики',
     'Ручная кофемолка с 40 степенями помола — от эспрессо до френч-пресса.',
     679000, 0, 'coffee', '{#F1ECE7,#E1D6CA}', '', FALSE, 40);
