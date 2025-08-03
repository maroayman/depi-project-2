# 📝 Go Note-Taking App with Ansible Deployment and EBS Backup

This project automates the deployment of a simple Go-based note-taking web application using **Ansible**, with data persistence in **SQLite** and automatic backups to an attached **EBS volume** on AWS EC2.

---

## 🚀 Project Overview

- **EC2 #1** (Controller):
  - Hosts Ansible
  - Connects to node over private IP
  - Pushes code, compiles, and runs Go app remotely

- **EC2 #2** (Node):
  - Runs the Go app
  - Stores notes in `notes.db` (SQLite)
  - Has EBS volume attached at `/mnt/backup` for backups

---

## ⚙️ Features

- Web-based note-taking app in Go
- SQLite database for local storage
- Ansible playbook to deploy and manage app remotely
- Automated backup of database to EBS volume
- Optional: systemd service to keep app running on boot

---

## 🧱 File Structure

```
go-noteapp-ansible/
├── README.md
├── inventory.ini                # Ansible inventory (private IP of node)
├── deploy-noteapp.yml          # Main playbook
├── main.go                     # Go note app source
├── node-key.pem                # SSH key for EC2 #2 (add to .gitignore)
├── .gitignore
└── roles/
    └── noteapp/
        └── tasks/
            └── main.yml        # Ansible role tasks
```

---

## ✅ Prerequisites

1. AWS Free Tier account
2. Two EC2 instances:
   - **Controller (EC2 #1)**: Amazon Linux, with Ansible installed
   - **Node (EC2 #2)**: Amazon Linux, Go + SQLite installed
3. An attached and mounted EBS volume at `/mnt/backup` on EC2 #2
4. Security group allowing ports **22** and **80**
5. SSH key (e.g. `node-key.pem`) with access to EC2 #2

---

## 📋 Example Inventory File

```ini
[node]
10.0.0.23 ansible_user=ec2-user ansible_ssh_private_key_file=./node-key.pem
```

---

## ▶️ Running the Playbook

On EC2 #1 (controller), clone this repo and run:

```bash
ansible-playbook -i inventory.ini deploy-noteapp.yml
```

This will:

- Copy the Go app to the node
- Compile it remotely
- Start it in the background or as a service
- Create a timestamped backup of `notes.db` to `/mnt/backup`

---

## 🌐 Access the App

Open in browser:

```
http://<EC2_2_PUBLIC_IP>
```

---

## 🔄 Systemd Service (Optional)

If enabled, the app is installed as a service:

```bash
sudo systemctl status noteapp
```

To enable/start manually:

```bash
sudo systemctl enable noteapp
sudo systemctl start noteapp
```

---

## 🧩 Bonus: Backup Details

Every time the playbook runs, it saves a snapshot of `notes.db` like:

```
/mnt/backup/notes-2025-08-02_01-23-45.db
```

You can add a cron job in the future for scheduled backups.

---

## 🔐 .gitignore Sample

```gitignore
node-key.pem
*.db
*.log
*.out
```

---

## 📜 License

MIT
