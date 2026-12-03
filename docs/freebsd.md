# FreeBSD service

The [rc.d script](../contrib/freebsd/timme) starts Timme through FreeBSD's `daemon` supervisor.
Timme runs as the `timme` account.
The supervisor runs as root and records its PID (process number) in `/var/run/timme.pid`.
Stop requests reach Timme as SIGTERM and permit its normal five-second shutdown.

## Install

Build the binary from the repository directory on your build computer:

```sh
make build-freebsd
```

For an arm64 server, use `make build-freebsd FREEBSD_GOARCH=arm64`.
Copy the binary and the `contrib/freebsd` directory to the FreeBSD server.
The following commands require root on that server.
They assume that the repository files and amd64 binary are in the current directory.
For arm64, replace the binary filename below with `bin/timme-freebsd-arm64`.

1. Create a service group and account.

   ```sh
   pw groupadd timme
   pw useradd timme -g timme -d /var/db/timme -s /usr/sbin/nologin -w no -c 'Timme service'
   ```

2. Install the binary and service script.

   ```sh
   install -d -o root -g wheel -m 0755 /usr/local/sbin /usr/local/etc/rc.d
   install -o root -g wheel -m 0755 bin/timme-freebsd-amd64 /usr/local/sbin/timme
   install -o root -g wheel -m 0555 contrib/freebsd/timme /usr/local/etc/rc.d/timme
   ```

3. Create the data and authorized key directories.

   ```sh
   install -d -o timme -g timme -m 0700 /var/db/timme
   install -d -o root -g timme -m 0750 /usr/local/etc/timme /usr/local/etc/timme/authorized_keys
   ```

4. Install the example configuration.

   ```sh
   install -o root -g timme -m 0640 contrib/freebsd/timme.yaml /usr/local/etc/timme.yaml
   ```

5. Copy Alice's public key to the server as `/tmp/alice.pub`.
6. Approve that key for Timme username `alice`.

   ```sh
   install -o root -g timme -m 0640 /tmp/alice.pub /usr/local/etc/timme/authorized_keys/alice
   ```

Timme usernames do not require operating system accounts.
The service account reads the approved keys, but only root can change them.
Timme creates the database and host key at its first start.

## Configure

Edit `/usr/local/etc/timme.yaml` before starting the service.
The [example](../contrib/freebsd/timme.yaml) uses absolute paths and listens on `127.0.0.1:23234`.
For access from other computers, set `address` to the server's IP address and port, or `0.0.0.0:23234`.
Set `timezone` to the timezone for the consultants.
For all server fields, see [configuration](administration.md#configuration).

The service starts with `/` as its working directory.
Use absolute paths for the database, host key, and authorized key directory.
Keep `/var/db/timme` owned by the service account.
Keep the YAML file and authorized keys owned by root and readable by the service group.

The script accepts these variables in `/etc/rc.conf`:

| Variable | Default | Purpose |
| --- | --- | --- |
| `timme_enable` | `NO` | Enable startup at boot. |
| `timme_run_user` | `timme` | Account for the server process. |
| `timme_command` | `/usr/local/sbin/timme` | Absolute binary path. |
| `timme_config` | `/usr/local/etc/timme.yaml` | Absolute YAML path. |
| `timme_logfile` | `/var/log/timme.log` | Absolute log path. |

For a different YAML location, use:

```sh
sysrc timme_config=/usr/local/etc/timme-production.yaml
```

If you change the service account, give that account access to the configured data and keys.
Restart the service after configuration changes.

## Start and stop

As root on the FreeBSD server, enable startup at boot:

```sh
sysrc timme_enable=YES
```

Start the service:

```sh
service timme start
service timme status
```

Make sure that the status shows a running process.
If startup fails, read `/var/log/timme.log`.
The supervisor can start before Timme finishes opening its database and SSH listener.

To restart or stop the service, use:

```sh
service timme restart
service timme stop
```

To disable startup at boot, use:

```sh
sysrc timme_enable=NO
```

This command does not stop a running service.
Use `service timme stop` to stop it.

From a client computer, connect with the approved key:

```sh
ssh -t -p 23234 alice@server.example.com
```

Replace `server.example.com` with the server hostname.
Compare the client prompt with the host key fingerprint before accepting it.
On the FreeBSD server, show the fingerprint with:

```sh
ssh-keygen -lf /var/db/timme/ssh_host_ed25519_key.pub
```

## Logs and backups

The supervisor appends standard output and standard error to `/var/log/timme.log`.
New log files use mode `0600`.
To install log rotation as root, use:

```sh
install -d -o root -g wheel -m 0755 /usr/local/etc/newsyslog.conf.d
install -o root -g wheel -m 0644 contrib/freebsd/timme.newsyslog /usr/local/etc/newsyslog.conf.d/timme.conf
```

The supplied rule rotates at 1,024 KiB and keeps seven compressed logs.
It signals the supervisor to reopen the file without restarting Timme.
If you change `timme_logfile`, change the log path in the rotation rule too.
To preview the rules without rotating logs, use `newsyslog -n`.

Stop the service before copying `/var/db/timme/timme.db` for a backup.
Preserve the host key and authorized keys too.
See [shutdown and backup](administration.md#shutdown-and-backup).
For a binary upgrade, follow [database upgrades](administration.md#database-upgrades).

The script follows FreeBSD's [rc.d conventions](https://docs.freebsd.org/en/articles/rc-scripting/).
The [daemon manual](https://man.freebsd.org/cgi/man.cgi?query=daemon&sektion=8&manpath=FreeBSD+14.3-RELEASE) describes supervision and signal forwarding.
