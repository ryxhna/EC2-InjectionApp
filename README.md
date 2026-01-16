# Game Catalog Web Application

This is a simple Golang web application running behind **Nginx** with **MySQL** as the database, fully containerized using **Docker Compose** and deployable on a low-cost **AWS EC2** instance.


## Prerequisites

Before deploying, make sure you have:
- An AWS account
- An EC2 instance running Ubuntu 22.04
- Port **80** and **22** opened in the EC2 security group


## Tech Stack

- Golang (Backend API)
- MySQL 8.0 (Database)
- Nginx (Web Server & Reverse Proxy)
- Docker & Docker Compose
- AWS EC2 (Ubuntu 22.04)


## Architecture

```
Internet
   │
AWS EC2 (Public IP)
   │
Nginx (Port 80)
   └──> Golang API (Port 8081)
   └──> MySQL (Port 3306)
```

---

## Step 1 — Create EC2 (Minimum Cost)

1. Go to AWS EC2 → Launch Instance
2. Choose:
   - **AMI**: Ubuntu Server 22.04 LTS
   - **Instance Type**: `t3a.nano` (free tier eligible)
3. Create or select a key pair
4. In **Security Group**, allow:
   - Allow SSH traffic from TCP 22 (SSH)
   - Allow HTTP traffic from the internet TCP 80 (HTTP)
5. Launch the instance


## Step 2 — Connect to the server

```bash
ssh -i your-key.pem ubuntu@<EC2_PUBLIC_IP>
```


## Step 3 — Install Docker

```bash
sudo apt update
sudo apt install -y docker.io docker-compose git
sudo usermod -aG docker ubuntu
logout
```

Login again:

```bash
ssh -i your-key.pem ubuntu@<EC2_PUBLIC_IP>
```


## Step 4 — Clone from GitLab

```bash
git clone https://gitlab.com/<your-username>/<your-repo>.git
cd <your-repo>
```


## Step 5 — Run the application

```bash
docker compose up -d
```

Check containers:
```bash
docker ps
```

You should see:
- mysql
- golang-app
- nginx


## Step 6 — Access the website

Open your browser:
```
http://<EC2_PUBLIC_IP>
```
You should now see the Game Catalog web page.

---

## Troubleshooting

Check logs:
```bash
docker logs nginx
docker logs golang-app
docker logs mysql
```

Restart everything:
```bash
docker compose down
docker compose up -d
```

---

## Database Initialization

The database is automatically created from:
```
gameCatalog.sql
```

It is loaded into MySQL when the container starts for the first time.

---

## Local Development (Optional)

You can also run it locally:
```bash
docker compose up
```

Open:
```
http://localhost
```