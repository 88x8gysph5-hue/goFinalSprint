CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL ,
    title VARCHAR(128) NOT NULL DEFAULT '',
    comment TEXT ,
    repeat VARCHAR(128) NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS id_date ON scheduler (date);