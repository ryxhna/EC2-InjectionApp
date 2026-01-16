# Ketika udah build ini itu, fixing di lokal, dll
# Ini cara buat connect lagi to EC2
```
ssh -T git@gitlab.com
ssh -i ~/.ssh/OpenSSH.pem ec2-user@35.88.47.198
```

## Ritual Update
```
sudo dnf update && sudo dnf upgrade -y 
sudo dnf install golang -y
sudo dnf install docker -y
sudo dnf install git -y
sudo dnf install mariadb105-server -y
```

## Install perintilan
```
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

mkdir -p ~/.docker/cli-plugins
curl -SL https://github.com/docker/buildx/releases/download/v0.17.1/buildx-v0.17.1.linux-amd64 -o ~/.docker/cli-plugins/docker-buildx
ln -s /usr/local/bin/docker-compose ~/.docker/cli-plugins/docker-compose
chmod +x ~/.docker/cli-plugins/docker-buildx
docker buildx version

sudo systemctl start docker
sudo systemctl enable docker
sudo usermod -aG docker ec2-user
newgrp docker
docker ps
```

## Update isi EC2 sama GitLab yang baru
```
git clone https://gitlab.com/deployment-repo/ec2-injection-app.git
cd ec2-injection-app
```

<OPSIONAL - KALO ADA CHANGES AJA> --> git pull

## Jalanin SQL-nya
```
sudo systemctl start mysql
sudo systemctl status mysql
sudo mysql
```
--> Running file gameCatalog.sql

## Check 
- docker compose up -d --build
- http://35.88.47.198/ [PUBLIC-IP]

# Exite or leave
```
docker compose down
```