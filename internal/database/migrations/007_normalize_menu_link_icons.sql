UPDATE menu_links SET icon = substr(icon, 4) WHERE icon LIKE 'fa-%';
