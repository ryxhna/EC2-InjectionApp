# SINGKAT SAJA
Kalo ternyata portnya gabisa dipake, cek gara-gara apa?
- docker-compose logs app
- docker-compose logs nginx
- docker-compose logs db

Kalo ada 1 service yang ga jalan gimana?
- docker-compose up -d app

CONTAINER
- sudo lsof -i :8080
- sudo systemctl stop <NAMA_IMAGE>

SQL
- sudo ss -tulpn | grep :3306
- sudo systemctl stop <NAMA_USER>
- sudo systemctl stop mariadb


---
# BERSIHIN CONTAINER
```
docker-compose down
docker-compose up -d --build
docker ps
```

---
# RE-UPLOAD CODE BY GITLAB
LOKAL KOMPUTER
```
git init
git add .
git commit -m "Fixing nginx.conf"
git push origin main
```

EC2-INSTANCE
```
git pull
```

JALANIN ULANG DOCKER BUILD & CEK
```
docker-compose up -d --build
docker ps
docker-compose logs app
```