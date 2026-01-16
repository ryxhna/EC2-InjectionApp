# CATATAN BELAJAR
## Fixing Docker-Port yang Bentrok

Jadi, kalo misal kamu deploy ke 8080 ternyata gabisa karena portnya udah dipake
Biasanya errornya tuh kaya gini:

```
Connected to MySQL
2026/01/14 22:56:25 Server running on :8080
2026/01/14 22:56:25 listen tcp :8080: bind: address already in use
exit status 1
```

---

## Gimana cara solvenya?
Cek siapa yang pakai port 8080, ada dua cara:
1. docker ps   
2. sudo lsof -i :8080

---

#### CARA 1
Ketauan nih ada, MISALNYA: "ui-ui-1   0.0.0.0:8888->8080"
Langsung aja sikat
- docker stop ui-ui-1       --> Menghentikan container.
- docker rm ui-ui-1         --> Menghapus sisa container.

Atau bisa pake ini biar lebih aman kalau itu berasal dari docker-compose lama.
- docker compose down       --> Memastikan semua resource dari file compose sebelumnya sudah dilepas.

#### CARA 2 
Misal setelah running <sudo lsof -i :8080>, ternyata ada yang jalan for example
- CONTAINER java
- IMAGE jenkins

Bisa langsung berhentiin aja: 
- sudo systemctl stop jenkins
