# NoteApp Deployment with Ansible on AWS EC2

This project automates the deployment of a simple Go-based note-taking web application on an AWS EC2 instance using Ansible. It also sets up automatic daily backups for the app's SQLite database.

## Features

- Deploys a Go web application to a remote EC2 instance  
- Installs Go and required packages using Ansible  
- Copies source code from controller to the node  
- Builds and runs the application using `nohup`  
- Sets up a mounted volume for database backups  
- Configures a daily cron job to back up the SQLite database  

## Prerequisites

- AWS EC2 instances:
  - **Controller**: With Ansible installed
  - **Node**: Target instance to deploy the app
- Security group allowing HTTP (port 80) access
- Ansible installed on the controller instance
- SSH access between controller and node (e.g., via PEM key)
- Go source code located in `app/` directory

## Project Structure

```
noteapp/
├── app/                     # Go app source code
│   ├── main.go
│   ├── go.mod
│   └── go.sum
├── inventory.ini            # Ansible inventory (private or public IP)
├── deploy-noteapp.yml       # Main playbook that calls the role
├── roles/
│   └── noteapp/
│       ├── tasks/
│       │   └── main.yml     # Contains all tasks: install, build, run, backup
│       ├── files/           # Optional
│       └── templates/       # Optional
```

## How to Deploy

1. SSH into your **controller** instance.

2. Make sure the `inventory.ini` contains the node’s IP (private or public):

   ```ini
   [web]
   172.31.x.x ansible_user=ec2-user ansible_ssh_private_key_file=~/.ssh/key.pem
   ```

3. Run the Ansible playbook:

   ```bash
   ansible-playbook -i inventory.ini deploy-noteapp.yml
   ```

## Application Access

- Open your browser and go to:
  
  ```
  http://<node-public-ip>
  ```

- The Go app should be running on port 80.

- Confirm with:

  ```bash
  sudo lsof -i :80
  ```

## Backup System

- A mounted volume (e.g., `/mnt/backup`) is used to store database backups.

- A cron job is added to run daily at 1:00 AM:

  ```bash
  cp /home/ec2-user/noteapp/notes.db /mnt/backup/notes_$(date +\%F).db
  ```

- Check that the cron job was registered:

  ```bash
  crontab -l
  ```

- To manually verify backups:

  ```bash
  ls /mnt/backup
  ```

## Notes

- Make sure Go is installed and accessible via PATH on the remote instance.
- Ensure the backup disk (e.g., `/dev/xvdb`) is formatted and mounted on `/mnt/backup`.
- You can customize `app_dir` by editing the variable in your playbook or role.

## License

MIT License (optional)
