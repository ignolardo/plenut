DBUSER=root
DBSECRET=helloworld
DBNAME=blog_service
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

migration_new:
	migrate create -ext sql -dir db/migration -seq $(name)

