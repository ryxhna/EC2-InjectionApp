## CATATAN PERTAMA KALI RUNNING (dokumentasi berjalan)
Jangan lupa ini dulu:
- go mod init EC2-Injection-App
- go mod tidy


## Bikin SSH Key (GitLab to Local)
- ls -al ~/.ssh
- ssh-keygen -t ed25519 -C "ghina.desrizky@gmail.com"
- cat ~/.ssh/id_ed25519.pub     -->> catet/copy tuh

## Open GitLab di browser.
1. Klik foto profil di pojok kanan atas -> Preferences (atau Settings).
2. Cari menu SSH Keys di sisi kiri.
3. Klik tombol Add new key.
4. Paste teks ke kotak Key.
5. Beri judul bebas di bagian Title (misal: "Laptop Ghina").
6. Klik Add key.

## Running Your Code in EC2 Instance
Test Connection: sh -T git@gitlab.com
Format: ssh -i yourkey.pem ubuntu@54.201.xxx.xxx
SIKATTTTTTT
```
ssh -i "/mnt/c/Users/Ghina Desrizkymalia/Downloads/OpenSSH.pem" ec2-user@35.88.47.198
cp "/mnt/c/Users/Ghina Desrizkymalia/Downloads/OpenSSH.pem" ~/.ssh/
chmod 400 ~/.ssh/OpenSSH.pem
ssh -i ~/.ssh/OpenSSH.pem ec2-user@35.88.47.198
```

## Install Docker
```
sudo apt update
sudo apt upgrade -y
sudo apt update && sudo apt upgrade -y

sudo apt-get purge -y containerd.io
sudo apt-get autoremove -y
sudo apt-get update
sudo apt-get install -y docker.io docker-compose

sudo usermod -aG docker $USER
logout
```

## Clone GitLab Repository
```
sudo yum update -y
sudo yum install git -y
git --version
git clone https://gitlab.com/deployment-repo/ec2-injection-app.git
```

## Run All
```
sudo yum install docker -y
sudo systemctl start docker
sudo systemctl enable docker
sudo usermod -aG docker ec2-user

sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
docker-compose --version
cd ec2-injection-app
```

## Permission
```
newgrp docker
docker ps
docker-compose up -d --build
```
```
mkdir -p ~/.docker/cli-plugins
curl -SL https://github.com/docker/buildx/releases/download/v0.17.1/buildx-v0.17.1.linux-amd64 -o ~/.docker/cli-plugins/docker-buildx
ln -s /usr/local/bin/docker-compose ~/.docker/cli-plugins/docker-compose
chmod +x ~/.docker/cli-plugins/docker-buildx
docker buildx version
```

## Rebuild
```
git pull
docker compose down
docker compose up -d --build
```