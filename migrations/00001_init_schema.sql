-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS T_derevo (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    isparent TEXT DEFAULT NULL,
    idparent INTEGER DEFAULT NULL,
    level INTEGER DEFAULT NULL,
    datecreate TEXT DEFAULT NULL,
    dateedit TEXT DEFAULT NULL,
    meta_title TEXT,
    meta_descr TEXT,
    meta_keyw TEXT,
    date TEXT DEFAULT NULL,
    h1 TEXT,
    name TEXT,
    descr TEXT,
    img1 TEXT,
    img2 TEXT,
    path TEXT DEFAULT NULL,
    seopath TEXT DEFAULT NULL,
    fullpath TEXT DEFAULT NULL,
    type TEXT DEFAULT NULL,
    h_start TEXT NOT NULL DEFAULT '0',
    pos INTEGER NOT NULL DEFAULT 0,
    flag TEXT NOT NULL DEFAULT '0'
);

-- Covers menu & year listings: WHERE idparent = ? AND flag = '1' ORDER BY pos, id
CREATE INDEX idx_T_derevo_parent_flag_pos ON T_derevo(idparent, flag, pos, id);

CREATE TABLE IF NOT EXISTS T_catalog (
     id INTEGER PRIMARY KEY AUTOINCREMENT,
     isparent TEXT DEFAULT NULL,
     idparent INTEGER DEFAULT NULL,
     idcat INTEGER DEFAULT NULL,
     level INTEGER DEFAULT NULL,
     datecreate TEXT DEFAULT NULL,
     dateedit TEXT DEFAULT NULL,
     meta_title TEXT,
     meta_descr TEXT,
     meta_keyw TEXT,
     date TEXT DEFAULT NULL,
     h1 TEXT,
     name TEXT,
     anons TEXT,
     descr TEXT,
     img1 TEXT,
     img2 TEXT,
     price INTEGER DEFAULT NULL,
     discount INTEGER DEFAULT NULL,
     path TEXT DEFAULT NULL,
     seopath TEXT DEFAULT NULL,
     fullpath TEXT DEFAULT NULL,
     xpath TEXT,
     type TEXT DEFAULT NULL,
     h_start TEXT NOT NULL DEFAULT '0',
     pos INTEGER NOT NULL DEFAULT '0',
     flag TEXT NOT NULL DEFAULT '0'
);

-- Covers portfolio items by year: WHERE idcat = ? AND flag = '1' ORDER BY pos ASC, id ASC
CREATE INDEX idx_T_catalog_cat_flag_pos ON T_catalog(idcat, flag, pos, id);
-- Covers item lookup by URL slug: WHERE seopath = ?
CREATE INDEX idx_T_catalog_seopath ON T_catalog(seopath);
-- Covers private preview lookup: WHERE xpath = ?
CREATE INDEX idx_T_catalog_xpath ON T_catalog(xpath);

CREATE TABLE IF NOT EXISTS T_media (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    idp INTEGER DEFAULT NULL,
    path TEXT DEFAULT NULL,
    img TEXT,
    pos INTEGER DEFAULT NULL,
    flag TEXT DEFAULT '1'
);

-- Covers cover-image joins (WHERE path = 'catalog' AND pos = 50/1 AND idp = ?)
-- and gallery queries (WHERE idp = ? AND path = 'catalog' AND flag = '1' ORDER BY pos)
CREATE INDEX idx_T_media_path_pos_idp ON T_media(path, pos, idp);
CREATE INDEX idx_T_media_idp_path_flag_pos ON T_media(idp, path, flag, pos);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS T_media;
DROP TABLE IF EXISTS T_catalog;
DROP TABLE IF EXISTS T_derevo;
-- +goose StatementEnd
