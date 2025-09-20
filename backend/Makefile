DBUSER=root
DBSECRET=helloworld
DBNAME=plenut_service
DB_URL=mysql://$(DBUSER):$(DBSECRET)@localhost:3306/$(DBNAME)?sslmode=disable


build:
	go build -o ./bin/backend.exe ./cmd/main.go

clean:
	rm ./bin/gin-clean-template

# Start mysql container
mysql_install:
	docker run -itd --name mysql -p 3306:3306 -e MYSQL_ROOT_PASSWORD=$(DBSECRET) mysql

# Create database
db_create:
	docker exec -it mysql mysql -p$(DBSECRET) -e "create database $(DBNAME)"

table_create:
	docker exec -it mysql mysql -p$(DBSECRET) -e "use plenut_service;CREATE TABLE `courses` (`id` int unsigned NOT NULL AUTO_INCREMENT,`title` varchar(100) DEFAULT '',`desc` varchar(255) DEFAULT '',`thumbnail_url` varchar(255) DEFAULT '',`modified_by` varchar(100) DEFAULT '',`is_del` tinyint unsigned DEFAULT '0' COMMENT ' 01',`state` tinyint unsigned DEFAULT '1' COMMENT ' 01',PRIMARY KEY (`id`));"
	docker exec -it mysql mysql -p$(DBSECRET) -e "use plenut_service;CREATE TABLE `course_contents` (`id` int unsigned NOT NULL AUTO_INCREMENT,`course_id` int unsigned NOT NULL,`permissions` JSON,`pages` JSON,`participants` JSON,`modified_by` varchar(100) DEFAULT '',`is_del` tinyint unsigned DEFAULT '0' COMMENT ' 01',PRIMARY KEY (`id`));"

init_up:
	docker cp db/000001_init.up.sql mysql:/000001_init.up.sql
	docker exec -it mysql mysql -p$(DBSECRET) $(DBNAME) < /000001_init.up.sql

migration_new:
	migrate create -ext sql -dir db/migration -seq $(name)

