## Running
```
sudo apt update
sudo apt install mysql-server -y
sudo systemctl start mysql
sudo systemctl status mysql
sudo mysql
exit;
sudo systemctl stop mariadb
```

## Login user
```
mysql -u appuser -p
PASS: apppass

GRANT ALL PRIVILEGES ON catalog_database.* TO 'appuser'@'localhost';
FLUSH PRIVILEGES;
```

## Set Env
```
export DB_USER=appuser
export DB_PASS=apppass
export DB_NAME=catalog_database
export DB_HOST=127.0.0.1
export DB_PORT=3306
```

// NOTES: ini best practices, karena harusnya kan gabole pake root ya tp yaudah lah ini gajadi dipake jadinya pake root krn bingung.