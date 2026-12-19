-- Legacy Django-era default cover/logo images are no longer shipped.
-- New records use an empty string and the frontend renders a styled placeholder.
UPDATE articles SET img_link = '' WHERE img_link = 'article/default/default.png';
UPDATE subjects SET cover_image = '' WHERE cover_image = 'subject/default/default.png';
UPDATE friend_links SET logo = '' WHERE logo = 'friend/default/default.png';
