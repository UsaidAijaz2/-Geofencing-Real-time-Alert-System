#!/bin/bash
# Automate Docker & Firewall setup for Oracle Linux

# 1. Install Docker
dnf config-manager --add-repo=https://download.docker.com/linux/centos/docker-ce.repo
dnf install -y --setopt=install_weak_deps=False docker-ce docker-ce-cli containerd.io

# 2. Start Docker
systemctl enable --now docker
usermod -aG docker opc

# 3. Install Docker Compose
curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
chmod +x /usr/local/bin/docker-compose

# 4. Configure Firewall (OCI Port Openings)
firewall-cmd --permanent --add-port=3000/tcp
firewall-cmd --permanent --add-port=8080/tcp
firewall-cmd --reload
