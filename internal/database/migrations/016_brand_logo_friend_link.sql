-- Use the new site brand logo for the site's own friend link instead of the legacy image.
UPDATE friend_links
SET logo = '/static/blog/img/brand-logo.png'
WHERE lower(name) = 'tendcode' OR lower(link) LIKE '%://tendcode.com%';
