#!/usr/bin/env python3
"""Import legacy Django/MySQL blog data into the new SQLite database.

Usage:
    python3 tools/import_legacy_mysql.py --sqlite data/izone.db

Environment variables (or CLI flags):
    IZONE_MYSQL_HOST=127.0.0.1 IZONE_MYSQL_PORT=3306
    IZONE_MYSQL_NAME=izone IZONE_MYSQL_USER=root IZONE_MYSQL_PASSWORD=python

Only the retained blog features are imported (articles, categories, tags,
keywords, subjects/topics, notes, projects, carousels, friend links, menu
links, about page, site config). Legacy comments/users/tools/etc. are skipped.
Media files are not copied here; copy the old media/ directory as-is.
"""
import argparse
import json
import os
import sqlite3
import subprocess
import sys
from datetime import datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DEFAULT_SQLITE = ROOT / "data" / "izone.db"
MIGRATIONS_DIR = ROOT / "internal" / "database" / "migrations"


def mysql_cli():
    return os.environ.get("IZONE_MYSQL_CLIENT", "mysql")


def fetch_json_rows(table: str, columns: list[str], where: str = "") -> list[dict]:
    host = os.environ.get("IZONE_MYSQL_HOST", "127.0.0.1")
    port = os.environ.get("IZONE_MYSQL_PORT", "3306")
    name = os.environ.get("IZONE_MYSQL_NAME", "izone")
    user = os.environ.get("IZONE_MYSQL_USER", "root")
    password = os.environ.get("IZONE_MYSQL_PASSWORD", "python")
    pairs = ", ".join(f"'{col}', {col}" for col in columns)
    order = "ORDER BY id" if "id" in columns else ""
    sql = f"SELECT JSON_OBJECT({pairs}) FROM `{table}` {where} {order};"
    cmd = [
        mysql_cli(), f"-h{host}", f"-P{port}", f"-u{user}", f"-p{password}",
        name, "--batch", "--raw", "--skip-column-names", "-e", sql,
    ]
    proc = subprocess.run(cmd, capture_output=True, text=True)
    if proc.returncode != 0:
        sys.stderr.write(proc.stderr)
        raise SystemExit(f"failed to read {table} from MySQL")
    rows = []
    for line in proc.stdout.splitlines():
        line = line.strip()
        if line:
            rows.append(json.loads(line))
    return rows


def dt(v):
    if v is None:
        return ""
    s = str(v).strip()
    if len(s) > 19:
        s = s[:19]
    return s


def b(v):
    return 1 if v else 0


def s(v):
    return "" if v is None else str(v)


def ensure_schema(conn: sqlite3.Connection):
    for sql_file in sorted(MIGRATIONS_DIR.glob("*.sql")):
        conn.executescript(sql_file.read_text(encoding="utf-8"))
    conn.execute("CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL)")
    for sql_file in sorted(MIGRATIONS_DIR.glob("*.sql")):
        conn.execute(
            "INSERT OR IGNORE INTO schema_migrations(name, applied_at) VALUES (?, ?)",
            (sql_file.name, datetime.now().strftime("%Y-%m-%d %H:%M:%S")),
        )
    conn.commit()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--sqlite", default=str(DEFAULT_SQLITE))
    ap.add_argument("--no-clear", action="store_true", help="do not delete existing rows first")
    args = ap.parse_args()

    db_path = Path(args.sqlite)
    db_path.parent.mkdir(parents=True, exist_ok=True)
    conn = sqlite3.connect(db_path)
    conn.execute("PRAGMA foreign_keys = OFF")
    ensure_schema(conn)

    if not args.no_clear:
        for table in [
            "article_tags", "article_keywords", "articles", "topics", "subjects",
            "tags", "categories", "keywords", "notes", "projects", "carousels",
            "friend_links", "about_blog", "site_config", "menu_links", "article_daily_views",
        ]:
            conn.execute(f"DELETE FROM {table}")

    now = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
    has_admin = conn.execute("SELECT COUNT(*) FROM users").fetchone()[0] > 0
    author_id = 1 if has_admin else None

    counts = {}

    rows = fetch_json_rows("blog_category", ["id", "name", "slug", "description"])
    conn.executemany(
        "INSERT INTO categories(id, name, slug, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
        [(r["id"], s(r["name"]), s(r["slug"]), s(r["description"]), now, now) for r in rows],
    )
    counts["categories"] = len(rows)

    rows = fetch_json_rows("blog_tag", ["id", "name", "slug", "description"])
    conn.executemany(
        "INSERT INTO tags(id, name, slug, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
        [(r["id"], s(r["name"]), s(r["slug"]), s(r["description"]), now, now) for r in rows],
    )
    counts["tags"] = len(rows)

    rows = fetch_json_rows("blog_keyword", ["id", "name"])
    keyword_map = {}
    keyword_seen = {}
    for r in rows:
        name = s(r["name"]).strip()
        if name in keyword_seen:
            keyword_map[r["id"]] = keyword_seen[name]
            continue
        keyword_seen[name] = r["id"]
        keyword_map[r["id"]] = r["id"]
    conn.executemany(
        "INSERT INTO keywords(id, name) VALUES (?, ?)",
        [(kid, name) for name, kid in keyword_seen.items()],
    )
    counts["keywords"] = len(keyword_seen)

    rows = fetch_json_rows(
        "blog_subject",
        ["id", "name", "status", "description", "sort_order", "cover_image", "create_date", "update_date"],
    )
    conn.executemany(
        "INSERT INTO subjects(id, name, status, description, sort_order, cover_image, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
        [
            (
                r["id"], s(r["name"]), s(r["status"]) or "ongoing", s(r["description"]),
                int(r["sort_order"] or 99), s(r["cover_image"]) or "subject/default/default.png",
                dt(r["create_date"]) or now, dt(r["update_date"]) or now,
            )
            for r in rows
        ],
    )
    counts["subjects"] = len(rows)

    rows = fetch_json_rows("blog_topic", ["id", "name", "subject_id", "sort_order", "create_date", "update_date"])
    conn.executemany(
        "INSERT INTO topics(id, name, subject_id, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
        [
            (r["id"], s(r["name"]), r["subject_id"], int(r["sort_order"] or 99), dt(r["create_date"]) or now, dt(r["update_date"]) or now)
            for r in rows
        ],
    )
    counts["topics"] = len(rows)

    rows = fetch_json_rows(
        "blog_article",
        [
            "id", "title", "summary", "body", "img_link", "create_date", "update_date",
            "views", "slug", "is_top", "is_publish", "category_id", "topic_id",
            "topic_order", "topic_short_title",
        ],
    )
    conn.executemany(
        """INSERT INTO articles(id, author_id, title, summary, body, img_link, created_at, updated_at,
            views, slug, is_top, is_publish, category_id, topic_id, topic_order, topic_short_title)
           VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)""",
        [
            (
                r["id"], author_id, s(r["title"]), s(r["summary"]), s(r["body"]),
                s(r["img_link"]) or "article/default/default.png",
                dt(r["create_date"]) or now, dt(r["update_date"]) or now,
                int(r["views"] or 0), s(r["slug"]), b(r["is_top"]), b(r["is_publish"]),
                r["category_id"],
                r["topic_id"] if r["topic_id"] not in (0, None) else None,
                r["topic_order"] if r["topic_order"] is not None else None,
                r["topic_short_title"] if r["topic_short_title"] not in (None, "") else None,
            )
            for r in rows
        ],
    )
    counts["articles"] = len(rows)

    rows = fetch_json_rows("blog_article_tags", ["article_id", "tag_id"])
    conn.executemany("INSERT OR IGNORE INTO article_tags(article_id, tag_id) VALUES (?, ?)",
                     [(r["article_id"], r["tag_id"]) for r in rows])
    counts["article_tags"] = len(rows)

    rows = fetch_json_rows("blog_article_keywords", ["article_id", "keyword_id"])
    conn.executemany(
        "INSERT OR IGNORE INTO article_keywords(article_id, keyword_id) VALUES (?, ?)",
        [(r["article_id"], keyword_map.get(r["keyword_id"], r["keyword_id"])) for r in rows],
    )
    counts["article_keywords"] = len(rows)

    rows = fetch_json_rows("blog_note", ["id", "title", "content", "tags", "is_publish", "create_date", "update_date"])
    conn.executemany(
        "INSERT INTO notes(id, title, content, tags, is_publish, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
        [
            (r["id"], s(r["title"]), s(r["content"]), s(r["tags"]), b(r["is_publish"]), dt(r["create_date"]) or now, dt(r["update_date"]) or now)
            for r in rows
        ],
    )
    counts["notes"] = len(rows)

    rows = fetch_json_rows(
        "blog_project",
        ["id", "name", "description", "link", "sort_order", "cover_image", "create_date", "update_date"],
    )
    conn.executemany(
        "INSERT INTO projects(id, name, description, link, sort_order, cover_image, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
        [
            (
                r["id"], s(r["name"]), s(r["description"]), s(r["link"]), int(r["sort_order"] or 99),
                s(r["cover_image"]) or "subject/default/default.png",
                dt(r["create_date"]) or now, dt(r["update_date"]) or now,
            )
            for r in rows
        ],
    )
    counts["projects"] = len(rows)

    rows = fetch_json_rows("blog_carousel", ["id", "number", "title", "content", "img_url", "url"])
    conn.executemany(
        "INSERT INTO carousels(id, number, title, content, img_url, url) VALUES (?, ?, ?, ?, ?, ?)",
        [
            (r["id"], int(r["number"] or 1), s(r["title"]), s(r["content"]), s(r["img_url"]), s(r["url"]) or "#")
            for r in rows
        ],
    )
    counts["carousels"] = len(rows)

    rows = fetch_json_rows(
        "blog_friendlink",
        ["id", "name", "description", "link", "logo", "create_date", "is_active", "is_show", "not_show_reason"],
    )
    conn.executemany(
        "INSERT INTO friend_links(id, name, description, link, logo, created_at, is_active, is_show, not_show_reason) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
        [
            (
                r["id"], s(r["name"]), s(r["description"]), s(r["link"]),
                s(r["logo"]) or "friend/default/default.png", dt(r["create_date"]) or now,
                b(r["is_active"]), b(r["is_show"]), s(r["not_show_reason"]),
            )
            for r in rows
        ],
    )
    counts["friend_links"] = len(rows)

    rows = fetch_json_rows("blog_aboutblog", ["id", "body", "create_date", "update_date"])
    conn.executemany(
        "INSERT INTO about_blog(id, body, created_at, updated_at) VALUES (?, ?, ?, ?)",
        [(r["id"], s(r["body"]), dt(r["create_date"]) or now, dt(r["update_date"]) or now) for r in rows],
    )
    counts["about_blog"] = len(rows)

    rows = fetch_json_rows("blog_siteconfig", ["id", "config_data"])
    if rows:
        conn.execute(
            "INSERT INTO site_config(id, config_data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET config_data = excluded.config_data",
            (s(rows[0]["config_data"]),),
        )
    counts["site_config"] = len(rows)

    rows = fetch_json_rows("blog_menulink", ["id", "name", "icon", "link", "title", "active", "sort_order"])
    conn.executemany(
        "INSERT INTO menu_links(id, name, icon, link, title, active, sort_order) VALUES (?, ?, ?, ?, ?, ?, ?)",
        [
            (r["id"], s(r["name"]), s(r["icon"]), s(r["link"]), s(r["title"]), b(r["active"]), int(r["sort_order"] or 99))
            for r in rows
        ],
    )
    counts["menu_links"] = len(rows)

    # Rebuild FTS index from external content table.
    conn.execute("INSERT INTO articles_fts(articles_fts) VALUES('rebuild')")
    conn.commit()
    conn.close()

    print("Imported into", db_path)
    for k, v in counts.items():
        print(f"  {k}: {v}")


if __name__ == "__main__":
    main()
