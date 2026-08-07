CREATE TABLE IF NOT EXISTS userstable (
    ID int generated always as identity PRIMARY KEY,
    Username TEXT NOT NULL,
    Age int not null,
    Hobbies TEXT[] not null
);