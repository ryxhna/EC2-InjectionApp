# GITLAB COMMAND FULL
Delete Cache
```
git rm -r --cached .
git add .
git commit -m "Documentation"
git push origin main
```

Rebuild
```
git pull
docker compose down
docker compose up -d --build
```

### Clone Specific Branch
git clone -b sql-injection https://gitlab.com/deployment-repo/ec2-injection-app.git

### Upload Code to GitLab (self-notes)
```
git config --local user.name "<USER-NAME>"
git config --local user.email "<EMAIL>"
```

### Create a new repository
```
git clone git@gitlab.com:deployment-repo/ec2-injection-app.git
cd ec2-injection-app
git switch --create main
touch README.md
git add README.md
git commit -m "add README"
git push --set-upstream origin main
```

### Push an existing folder
```
Go to your folder
cd existing_folder
```

### Configure the Git repository
```
git init --initial-branch=main --object-format=sha1
git remote add origin git@gitlab.com:deployment-repo/ec2-injection-app.git
git add .
git commit -m "Initial commit"
git push --set-upstream origin main
```

### Push an existing Git repository
Go to your repository
```
cd existing_repo
```

Configure the Git repository
```
git remote rename origin old-origin
git remote add origin git@gitlab.com:deployment-repo/ec2-injection-app.git
git push --set-upstream origin --all
git push --set-upstream origin --tags
```

### Create and Move to New Branch
```
git checkout main
git pull origin main
git checkout -b sql-injection
git push origin sql-injection
```

### Push to GitHub Repository
```
git remote -v
git init
git remote add GitHub git@github.com:ryxhna/EC2-InjectionApp.git
git remote set-url GitHub https://github.com/ryxhna/EC2-InjectionApp.git
git checkout --orphan sql-injection-baru
git add .
git commit -m "SQL Injection App"
git branch -m sql-injection
git push GitHub sql-injection --force
```