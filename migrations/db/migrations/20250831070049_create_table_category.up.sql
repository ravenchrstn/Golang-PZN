CREATE TABLE category
(
    id INT NOT NULL AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
) ENGINE = InnoDB;

-- perubahan update akan dilihat dari versi table schema_migrations
-- migrate create -ext sql -dir db/migrations create_table_third  
-- migrate -database "mysql://root:@tcp(localhost:3306)/golang_migration" -path db/migrations down  
-- migrate -database "mysql://root:@tcp(localhost:3306)/golang_migration" -path db/migrations version -> untuk melihat versi sekarang
-- migrate -database "mysql://root:@tcp(localhost:3306)/golang_migration" -path db/migrations force 20250831081120 -> untuk mengubah versi kalau mengalami dirty state