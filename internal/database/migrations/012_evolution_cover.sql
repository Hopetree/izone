ALTER TABLE evolution_works ADD COLUMN cover_image TEXT NOT NULL DEFAULT '';

UPDATE evolution_works SET cover_image = '/static/evolution/covers/pelican-bike-2026-12-15-deepseek-v4-1-flash.jpg'
WHERE artifact_filename = 'pelican-riding-bicycle-2026-12-15-deepseek-v4.1-flash.html';

UPDATE evolution_works SET cover_image = '/static/evolution/covers/pelican-bike-2026-12-16-deepseek-v4-1-flash-free.jpg'
WHERE artifact_filename = 'pelican-riding-bicycle-2026-12-16-deepseek-v4.1-flash-free.html';
