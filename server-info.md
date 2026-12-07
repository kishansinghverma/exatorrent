# OCI Ubuntu Server – Infrastructure & Configuration Documentation

**Document Type:** Infrastructure Technical Documentation  
**Server Hostname:** `t-box-instance`  
**Last Audit:** 07 December 2026  
**Primary Services:** Rclone, Google Drive, Samba, ExaTorrent

---

# 1. Infrastructure Overview

The server is hosted on Oracle Cloud Infrastructure (OCI) and runs Ubuntu 20.04 LTS.

The instance provides:
- Google Drive integration through Rclone.
- Google Drive mounted locally using FUSE.
- Samba file sharing for network clients.
- ExaTorrent storage using local disk.
- Systemd-managed services with startup dependencies.

## 1.1 Operating System

| Property | Value |
|---|---|
| Hostname | t-box-instance |
| OS | Ubuntu 20.04.6 LTS |
| Kernel | 5.15.0-1081-oracle |
| Architecture | x86_64 |
| Virtualization | KVM |
| CPU | AMD EPYC 7551 |
| vCPU | 2 |
| RAM | 952 MiB |
| Swap | 0 GB |
| Root filesystem | 146 GB |
| Root filesystem type | ext4 |

## 1.2 Network Configuration

| Property | Value |
|---|---|
| Network interface | ens3 |
| Private IP | 10.0.0.58 |
| Subnet | 10.0.0.0/24 |
| Gateway | 10.0.0.1 |
| Public IP | 80.225.238.105 (previously shared) |

---

# 2. Storage Architecture

The server uses two primary storage locations.

| Location | Description |
|---|---|
| `/srv/gdrive` | Google Drive mounted using Rclone |
| `/srv/exatorrent` | Local ExaTorrent storage |

## 2.1 Google Drive

Google Drive is mounted through Rclone using FUSE.

| Property | Value |
|---|---|
| Remote name | GDrive |
| Mount path | /srv/gdrive |
| Filesystem | fuse.rclone |
| Capacity reported | 5 TB |
| Used space reported | Approximately 256 GB |
| Mount owner UID | 1001 |
| Mount owner GID | 1001 |
| Allow other users | Enabled |

The 5 TB capacity is what the mounted filesystem reports. It should not be interpreted as verification of the actual Google Drive subscription quota.

## 2.2 ExaTorrent Storage

ExaTorrent uses a local directory:

`/root/exadir/torrents`

This directory is bind-mounted to:

`/srv/exatorrent`

The bind mount is configured in `/etc/fstab`:

```fstab
/root/exadir/torrents /srv/exatorrent none bind 0 0
```

The directory is exposed through the Samba Downloads share.

---

# 3. Rclone Configuration

## 3.1 Installation Details

| Property | Value |
|---|---|
| Binary | /usr/bin/rclone |
| Version | 1.75.0 |
| Remote | GDrive |
| Configuration file | /home/ubuntu/.config/rclone/rclone.conf |
| Configuration owner | ubuntu |
| Configuration permissions | 0600 |

The Rclone configuration file contains authentication credentials and must never be included in public documentation or source control.

## 3.2 Mount Configuration

Google Drive is mounted using the following command:

```bash
/usr/bin/rclone mount GDrive: /srv/gdrive \
    --allow-other \
    --vfs-cache-mode full \
    --vfs-cache-max-size 15G \
    --vfs-cache-max-age 24h \
    --dir-cache-time 10m \
    --poll-interval 1m \
    --buffer-size 32M
```

### Mount Options

| Option | Value | Purpose |
|---|---|---|
| --allow-other | Enabled | Allows other local users to access the mount |
| --vfs-cache-mode | full | Enables full VFS caching |
| --vfs-cache-max-size | 15G | Limits configured VFS cache size |
| --vfs-cache-max-age | 24h | Maximum cache age |
| --dir-cache-time | 10m | Directory listing cache duration |
| --poll-interval | 1m | Remote change polling interval |
| --buffer-size | 32M | Per-open-file buffer size |

## 3.3 VFS Cache

Cache directory:

`/home/ubuntu/.cache/rclone`

Configured maximum cache size:

`15 GB`

During the audit:

| Property | Observed value |
|---|---|
| Cache directory size (`du`) | Approximately 2.4 GB |
| Rclone-reported cache size | 2.374 GiB |
| Cached objects | 5 |
| Objects in use | 0 |
| Pending uploads | 0 |
| Active uploads | 0 |

The cache directory is local storage used by Rclone for VFS operations.

---

# 4. Rclone Systemd Service

Service file:

`/etc/systemd/system/rclone-gdrive.service`

## 4.1 Current Configuration

```ini
[Unit]
Description=Rclone Google Drive Mount
Wants=network-online.target
After=network-online.target
RequiresMountsFor=/srv/gdrive

[Service]
Type=notify
User=ubuntu
Group=ubuntu

ExecStart=/usr/bin/rclone mount GDrive: /srv/gdrive \
    --allow-other \
    --vfs-cache-mode full \
    --vfs-cache-max-size 15G \
    --vfs-cache-max-age 24h \
    --dir-cache-time 10m \
    --poll-interval 1m \
    --buffer-size 32M

ExecStop=/bin/fusermount3 -u /srv/gdrive

Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
```

## 4.2 Service Behavior

| Property | Configuration |
|---|---|
| Service type | notify |
| Execution user | ubuntu |
| Execution group | ubuntu |
| Restart policy | on-failure |
| Restart delay | 10 seconds |
| Startup dependency | network-online.target |
| Mount dependency | /srv/gdrive |
| Stop command | fusermount3 -u /srv/gdrive |
| Boot enabled | Yes |

## 4.3 Service Management

Check status:

```bash
sudo systemctl status rclone-gdrive
```

Start:

```bash
sudo systemctl start rclone-gdrive
```

Stop:

```bash
sudo systemctl stop rclone-gdrive
```

Restart:

```bash
sudo systemctl restart rclone-gdrive
```

Enable at boot:

```bash
sudo systemctl enable rclone-gdrive
```

View logs:

```bash
sudo journalctl -u rclone-gdrive -f
```

Inspect service definition:

```bash
sudo systemctl cat rclone-gdrive
```

---

# 5. Samba Configuration

## 5.1 Installation Details

| Property | Value |
|---|---|
| Samba version | 4.15.13-Ubuntu |
| Server role | Standalone server |
| Configuration | /etc/samba/smb.conf |
| Main service | smbd |
| NetBIOS service | nmbd |
| Authentication user | ubuntu |

## 5.2 Configured Shares

### Downloads

```ini
[Downloads]
    create mask = 0664
    directory mask = 0775
    path = /srv/exatorrent
    read only = No
    valid users = ubuntu
```

Purpose:

Provides network access to ExaTorrent downloads stored on the local filesystem.

### GDrive

```ini
[GDrive]
    path = /srv/gdrive
    read only = No
    valid users = ubuntu
```

Purpose:

Provides network access to the Google Drive mount.

Both shares are configured for read/write access and restrict valid users to `ubuntu`.

## 5.3 Samba Service Management

Check status:

```bash
sudo systemctl status smbd
sudo systemctl status nmbd
```

Restart:

```bash
sudo systemctl restart smbd
sudo systemctl restart nmbd
```

Validate configuration:

```bash
sudo testparm -s
```

List shares:

```bash
smbclient -L localhost -U ubuntu
```

---

# 6. Samba and Rclone Systemd Dependency

An important part of this infrastructure is the dependency between Samba and the Google Drive mount.

Samba must not start before the Google Drive filesystem is available.

## 6.1 Samba Vendor Service

Original service:

`/lib/systemd/system/smbd.service`

Relevant directives:

```ini
[Unit]
Description=Samba SMB Daemon
Wants=network-online.target
After=network.target network-online.target nmbd.service winbind.service

[Service]
Type=notify
PIDFile=/run/samba/smbd.pid
LimitNOFILE=16384
```

## 6.2 Samba Systemd Override

Override location:

`/etc/systemd/system/smbd.service.d/override.conf`

The confirmed dependency directives are:

```ini
[Unit]
Requires=rclone-gdrive.service
After=rclone-gdrive.service
RequiresMountsFor=/srv/gdrive
```

### Explanation

**Requires=rclone-gdrive.service**

Samba requires the Rclone service to be started successfully.

**After=rclone-gdrive.service**

Samba startup is ordered after Rclone startup.

**RequiresMountsFor=/srv/gdrive**

Systemd adds dependencies for mounts required to access the specified path.

### Dependency Flow

```text
network-online.target
        |
        v
rclone-gdrive.service
        |
        | Requires + After
        v
smbd.service
        |
        v
Samba GDrive Share
        |
        v
/srv/gdrive
        |
        v
Google Drive
```

Note: The diagram illustrates the intended service dependency. The exact mount readiness behavior should also be verified using the live systemd mount state.

### Important Operational Consideration

`Requires=` and `After=` ensure dependency and startup ordering. They do not provide the same runtime coupling as `BindsTo=`.

If Rclone unexpectedly terminates after Samba has started, the current configuration does not guarantee that Samba will automatically stop.

This behavior should be evaluated before changing the dependency strategy.

---

# 7. Uploading Files to Google Drive

Rclone can upload files directly without using the mounted filesystem.

The configured remote name is `GDrive:`.

## 7.1 Upload a Single File

```bash
rclone copy /home/ubuntu/backup.zip GDrive:/
```

## 7.2 Upload to a Specific Folder

```bash
rclone copy /home/ubuntu/backup.zip GDrive:/Backups/ -P
```

## 7.3 Upload an Entire Directory

```bash
rclone copy /home/ubuntu/backups GDrive:/Backups/ -P
```

## 7.4 Verify Uploaded Files

```bash
rclone ls GDrive:/Backups/
```

Inspect metadata:

```bash
rclone lsjson GDrive:/Backups/backup.zip
```

## 7.5 Copy vs Move vs Sync

| Command | Behavior |
|---|---|
| rclone copy | Copies files without deleting source files |
| rclone move | Moves files and removes successfully transferred source files |
| rclone sync | Makes the destination match the source and can delete destination files |

For backup operations, `rclone copy` is recommended.

Avoid using `sync` unless destination mirroring and deletion are explicitly intended.

## 7.6 Upload Through the Mounted Directory

Files can also be copied directly to the mount:

```bash
cp /home/ubuntu/backup.zip /srv/gdrive/Backups/
```

Alternatively:

```bash
mv /home/ubuntu/backup.zip /srv/gdrive/Backups/
```

For scripted server-side uploads, using the Rclone CLI provides explicit transfer progress and error reporting.

---

# 8. Networking and Listening Services

The audit identified the following listening ports.

| Port | Protocol | Service / Observation |
|---|---|---|
| 22 | TCP | SSH |
| 80 | TCP | Application/service listener |
| 111 | TCP/UDP | RPC portmapper |
| 137 | UDP | NetBIOS name service |
| 139 | TCP | NetBIOS session service |
| 445 | TCP | SMB |
| 42069 | TCP/UDP | Application/service listener |

The precise application ownership of every listener should be confirmed using:

```bash
sudo ss -tulpn
```

Private network configuration:

```text
Interface: ens3
Private IP: 10.0.0.58
Subnet: 10.0.0.0/24
Gateway: 10.0.0.1
```

The audit did not successfully collect privileged firewall rules.

OCI ingress rules, security lists and NSGs also require separate verification.

---

# 9. Local Users and Permissions

Primary execution user:

```text
Username: ubuntu
UID: 1001
GID: 1001
```

The user belongs to the sudo group.

Relevant directory ownership:

| Directory | Owner |
|---|---|
| /home/ubuntu | ubuntu:ubuntu |
| /srv/gdrive | ubuntu:ubuntu |
| /srv/exatorrent | ubuntu:ubuntu |

Rclone configuration permissions:

```text
-rw------- /home/ubuntu/.config/rclone/rclone.conf
```

This restricts the configuration file to its owner.

---

# 10. Troubleshooting and Recovery

## 10.1 Rclone Mount Not Available

Check:

```bash
systemctl status rclone-gdrive
findmnt /srv/gdrive
```

Inspect logs:

```bash
journalctl -u rclone-gdrive -n 100 --no-pager
```

Attempt restart:

```bash
sudo systemctl restart rclone-gdrive
```

## 10.2 FUSE Mount Issues

Check:

```bash
findmnt -t fuse.rclone
mount | grep rclone
pgrep -af rclone
```

If the service is stopped but the mount remains, inspect the mount state before attempting manual unmounting.

Normal unmount command:

```bash
sudo fusermount3 -u /srv/gdrive
```

Do not use forced or lazy unmounts without first checking for active file operations and pending uploads.

## 10.3 Samba Not Starting

Check both services:

```bash
sudo systemctl status rclone-gdrive
sudo systemctl status smbd
```

Validate Samba:

```bash
sudo testparm -s
```

Inspect dependency configuration:

```bash
sudo systemctl cat smbd
```

Inspect logs:

```bash
sudo journalctl -u smbd -n 100 --no-pager
```

## 10.4 Check Systemd Dependencies

```bash
systemctl show smbd \
    -p Requires \
    -p After \
    -p Wants \
    -p BindsTo
```

Reload systemd after configuration changes:

```bash
sudo systemctl daemon-reload
```

---

# 11. Security Considerations

The audit showed repeated SSH connection attempts and authentication attempts against common usernames.

Recommended security checks:

1. Verify SSH password authentication settings.
2. Prefer SSH public-key authentication.
3. Restrict SSH ingress using OCI network security rules.
4. Avoid exposing SMB ports 139 and 445 directly to the public internet.
5. Review RPC port 111 exposure.
6. Review application listeners on ports 80 and 42069.
7. Keep Rclone authentication configuration private.
8. Review Samba guest access and share permissions.
9. Keep Ubuntu packages and security updates current.

Firewall status and OCI network security rules remain unverified.

---

# 12. Backup and Restore Considerations

Important configuration files to preserve:

| File | Purpose |
|---|---|
| /etc/systemd/system/rclone-gdrive.service | Rclone mount service |
| /etc/systemd/system/smbd.service.d/override.conf | Samba dependency override |
| /etc/samba/smb.conf | Samba shares |
| /etc/fstab | Persistent ExaTorrent bind mount |
| /home/ubuntu/.config/rclone/rclone.conf | Rclone authentication and remote configuration |

The Rclone configuration file contains secrets and must be encrypted when backed up.

Do not store SSH private keys or Samba password databases in an unprotected backup.

---

# 13. Outstanding Investigation Items

The following items were not fully established by the initial audit.

- [ ] Verify OCI VCN, subnet and NSG ingress rules.
- [ ] Collect actual UFW and iptables rules using sudo.
- [ ] Verify SSH authentication configuration.
- [ ] Inspect Samba systemd override in its entirety.
- [ ] Verify Rclone service readiness and mount behavior.
- [ ] Evaluate Samba behavior if the Rclone mount unexpectedly disappears.
- [ ] Identify the exact service owning port 80.
- [ ] Identify the exact service owning port 42069.
- [ ] Document ExaTorrent systemd configuration and startup behavior.
- [ ] Verify backup and recovery procedures.
- [ ] Document actual Google Drive quota and account configuration.

---

# 14. Useful Administration Commands

### Rclone

```bash
rclone version
rclone listremotes
rclone config file
rclone about GDrive:
rclone lsd GDrive:
```

### Mount

```bash
findmnt /srv/gdrive
df -hT /srv/gdrive
du -sh /home/ubuntu/.cache/rclone
```

### Samba

```bash
sudo testparm -s
smbclient -L localhost -U ubuntu
sudo systemctl status smbd
sudo systemctl status nmbd
```

### Systemd

```bash
systemctl list-units --type=service --all
systemctl --failed
systemctl list-timers --all
```

### Network

```bash
ip -br address
ip route
sudo ss -tulpn
```

### Logs

```bash
sudo journalctl -p err -n 100
sudo journalctl -u rclone-gdrive -f
sudo journalctl -u smbd -f
```

---

# 15. Final Architecture Summary

The server uses Rclone as a Google Drive filesystem bridge.

Rclone mounts the remote `GDrive:` at `/srv/gdrive` through FUSE, using full VFS caching with a configured maximum of 15 GB.

Samba exposes the mounted filesystem through the `GDrive` share, allowing the `ubuntu` user to access remote storage over SMB.

A second Samba share, `Downloads`, exposes the local ExaTorrent storage at `/srv/exatorrent`.

The ExaTorrent directory is backed by `/root/exadir/torrents` through a persistent bind mount configured in `/etc/fstab`.

Systemd manages Rclone and Samba independently, with an explicit dependency ensuring that Samba is ordered after the Rclone service.

The overall architecture provides:

- Centralized Google Drive storage.
- Local filesystem access through FUSE.
- Network file sharing through Samba.
- Local torrent storage.
- Persistent mounts and service startup configuration.
- Direct uploads to Google Drive through the Rclone CLI.

**Documentation status:** Initial infrastructure discovery completed. Outstanding security, networking and recovery details require additional verification.