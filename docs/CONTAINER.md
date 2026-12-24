# Running cactusdb in a container

Step-by-step commands to run cactusdb in a container, from Windows, macOS or Linux, on:

| Platform | What it is | Go to |
|----------|------------|-------|
| **Docker Desktop** (dd) | Docker on your own Windows PC, Mac or Linux desktop | [1. Docker Desktop](#1-docker-desktop-dd) |
| **Docker CE** | Docker Engine on a Linux server, run on the server or from your PC or Mac over SSH | [2. Docker CE](#2-docker-ce-on-a-linux-server) |
| **k3s** | Lightweight Kubernetes on a Linux server, or in a Linux VM on Windows or macOS | [3. k3s](#3-k3s) |
| **Kubernetes** (k8s) | Any Kubernetes cluster, including Docker Desktop's own | [4. Kubernetes](#4-kubernetes-k8s) |

**You don't need a copy of the repository or Go.** Everything is built from, or downloaded
from, a [GitHub release](https://github.com/albievan/cactusDB/releases):

- **Docker** builds the image from [`deploy/release.Dockerfile`](../deploy/release.Dockerfile),
  straight from its GitHub address.
- **k3s and Kubernetes** apply [`deploy/kubernetes.yaml`](../deploy/kubernetes.yaml). The pod
  downloads the program when it starts, so there is no image to build or push.

Either way, the program for your processor (amd64 or arm64) is checked against the release's
`SHA256SUMS` before it is used.

Your **saved connections** (`cactus.conn.db`, and `cactus.key`, which encrypts their passwords)
and your **exports** are kept outside the container: in Docker volumes or in Kubernetes
PersistentVolumeClaims. Updating, restarting or re-creating the container keeps them.

> **Updating: the container does not update itself.** The web UI's *Install and restart*
> button is turned off in a container: a version installed inside it would be lost the next
> time the container is re-created. Each section below ends with its update steps:
> - **Docker:** rebuild the image, then re-create the container (three commands).
> - **k3s and Kubernetes:** one command, because the pod downloads the newest release every
>   time it starts.
>
> The ⤓ *Check for update* button at the top of cactusdb still tells you when a new version is
> out, and links here.

---

## 1. Docker Desktop (dd)

### Step 1: install Docker Desktop

| System | How |
|--------|-----|
| Windows 10/11 | Download and install [Docker Desktop for Windows](https://docs.docker.com/desktop/setup/install/windows-install/) (it uses WSL 2), or in PowerShell: `winget install -e --id Docker.DockerDesktop`. Start it once and wait until it says *Engine running*. |
| macOS | Download [Docker Desktop for Mac](https://docs.docker.com/desktop/setup/install/mac-install/) (Apple silicon or Intel), or `brew install --cask docker`. Start it once. |
| Linux desktop | [Docker Desktop for Linux](https://docs.docker.com/desktop/setup/install/linux/), or use Docker Engine as in [section 2](#2-docker-ce-on-a-linux-server). |

Check it works: `docker version` shows a *Server* part.

### Step 2: build the image and start cactusdb

**Windows (PowerShell):**

```powershell
docker build --pull -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker run -d --name cactusdb --restart unless-stopped -p 8080:8080 `
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export `
  cactusdb
```

**macOS and Linux (Terminal):**

```sh
docker build --pull -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker run -d --name cactusdb --restart unless-stopped -p 8080:8080 \
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export \
  cactusdb
```

### Step 3: open it

Open **http://localhost:8080**. From another computer, open `http://<this computer's address>:8080`.
To keep it to this computer only, use `-p 127.0.0.1:8080:8080` instead of `-p 8080:8080`.

| To | Command (the same on every system) |
|----|------------------------------------|
| See the log | `docker logs -f cactusdb` |
| See whether it's healthy | `docker ps --filter name=cactusdb` (STATUS shows `healthy`) |
| Stop / start | `docker stop cactusdb` / `docker start cactusdb` |
| Copy the exports to this computer | `docker cp cactusdb:/opt/cactusdb/export ./cactusdb-export` |
| Back up the saved connections | `docker cp cactusdb:/opt/cactusdb/conn ./cactusdb-conn-backup` (keep it safe: it holds `cactus.key`) |

**Exports straight into a folder on your computer:** replace `-v cactusdb-export:/opt/cactusdb/export`
in the `docker run` command with a folder:

- **Windows:** `-v C:\cactusdb\export:/opt/cactusdb/export`
- **macOS:** `-v "$HOME/cactusdb/export:/opt/cactusdb/export"`
- **Linux:** `-v "$HOME/cactusdb/export:/opt/cactusdb/export" --user "$(id -u):$(id -g)"`.
  Create the folder first, with `mkdir -p ~/cactusdb/export`. With `--user`, keep the saved
  connections in a folder too: `-v "$HOME/cactusdb/conn:/opt/cactusdb/conn"`, after
  `mkdir -p ~/cactusdb/conn`.

### Updating (Docker Desktop)

Rebuild the image without Docker's cache, so it downloads the newest release. Then replace the
container. The volumes, and with them your saved connections and exports, stay.

**Windows (PowerShell):**

```powershell
docker build --pull --no-cache -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker rm -f cactusdb
docker run -d --name cactusdb --restart unless-stopped -p 8080:8080 `
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export `
  cactusdb
docker image prune -f   # optional: removes the old, now unused image
```

**macOS and Linux:**

```sh
docker build --pull --no-cache -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker rm -f cactusdb
docker run -d --name cactusdb --restart unless-stopped -p 8080:8080 \
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export \
  cactusdb
docker image prune -f   # optional: removes the old, now unused image
```

Use the same `docker run` options as when you started it, such as a folder for exports or
`--remotelogin`. `docker logs cactusdb | head -3` then shows the new version, and so does the
version under the cactusdb logo.

**A particular version, or going back to one:** add `--build-arg CACTUSDB_VERSION=1.62.58` to the
`docker build` command, and tag it with that version as well, e.g. `-t cactusdb:1.62.58`. Run
that tag in the `docker run` command, in place of `cactusdb`.

---

## 2. Docker CE on a Linux server

Docker CE (Docker Engine) runs on Linux: Ubuntu, Debian, RHEL, Rocky, Fedora and others. You run
the commands **on the server**. You can also run them **from your Windows PC or Mac**, which then
drives the server's Docker over SSH, as in step 2b.

### Step 1: install Docker CE on the server

In an SSH session on the server:

```sh
curl -fsSL https://get.docker.com | sudo sh     # Docker's install script
sudo systemctl enable --now docker               # start now and at every boot
sudo usermod -aG docker "$USER"                  # use docker without sudo: log out and in again
```

If the server has a firewall, open the port, e.g. `sudo ufw allow 8080/tcp` (Ubuntu), or
`sudo firewall-cmd --add-port=8080/tcp --permanent && sudo firewall-cmd --reload` (RHEL, Rocky).

### Step 2a: start cactusdb, on the server

```sh
docker build --pull -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker run -d --name cactusdb --restart unless-stopped -p 8080:8080 \
  --add-host host.docker.internal:host-gateway \
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export \
  cactusdb --remotelogin
```

- `--remotelogin` makes everyone sign in first. Leave it out only on a network you trust. The
  log shows how to sign in the first time.
- `--add-host host.docker.internal:host-gateway` lets cactusdb reach databases on the server
  itself as `host.docker.internal`. Docker Desktop does this without being asked.

Open **http://&lt;server&gt;:8080**.

### Step 2b: or start it from your Windows PC or Mac, over SSH

You need the `docker` command on your computer (Docker Desktop is fine). You also need SSH key
access to the server, as a user in the server's `docker` group (step 1).

**Windows (PowerShell):**

```powershell
docker context create cactus-server --docker "host=ssh://admin@server.example.com"
docker --context cactus-server build --pull -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker --context cactus-server run -d --name cactusdb --restart unless-stopped -p 8080:8080 `
  --add-host host.docker.internal:host-gateway `
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export `
  cactusdb --remotelogin
```

**macOS and Linux:**

```sh
docker context create cactus-server --docker "host=ssh://admin@server.example.com"
docker --context cactus-server build --pull -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker --context cactus-server run -d --name cactusdb --restart unless-stopped -p 8080:8080 \
  --add-host host.docker.internal:host-gateway \
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export \
  cactusdb --remotelogin
```

The image is built on the server, for the server's processor. Replace `admin@server.example.com`
with your user and server. Every command from section 1's table works with
`--context cactus-server` added, e.g. `docker --context cactus-server logs -f cactusdb`.

### Updating (Docker CE)

On the server:

```sh
docker build --pull --no-cache -t cactusdb https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/release.Dockerfile
docker rm -f cactusdb
docker run -d --name cactusdb --restart unless-stopped -p 8080:8080 \
  --add-host host.docker.internal:host-gateway \
  -v cactusdb-conn:/opt/cactusdb/conn -v cactusdb-export:/opt/cactusdb/export \
  cactusdb --remotelogin
```

From your PC or Mac, run the same three commands with `--context cactus-server` after `docker`.
On Windows, end the continued lines with `` ` `` instead of `\`.

---

## 3. k3s

k3s runs on Linux. On a Linux server it takes one command to install. On Windows or macOS, run it
in a small Linux virtual machine; [Multipass](https://canonical.com/multipass) makes one with
one command.

### Step 1: install k3s

**On a Linux server**, in an SSH session:

```sh
curl -sfL https://get.k3s.io | sh -
sudo k3s kubectl get nodes          # Ready after a few seconds
```

**On macOS** (Terminal):

```sh
brew install --cask multipass
multipass launch --name k3s --cpus 2 --memory 2G --disk 10G
multipass exec k3s -- sh -c "curl -sfL https://get.k3s.io | sh -"
multipass exec k3s -- sudo k3s kubectl get nodes
```

**On Windows** (PowerShell; Multipass uses Hyper-V, or VirtualBox on Windows Home):

```powershell
winget install -e --id Canonical.Multipass
multipass launch --name k3s --cpus 2 --memory 2G --disk 10G
multipass exec k3s -- sh -c "curl -sfL https://get.k3s.io | sh -"
multipass exec k3s -- sudo k3s kubectl get nodes
```

### Step 2: deploy cactusdb

**On the Linux server:**

```sh
sudo k3s kubectl apply -f https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/kubernetes.yaml
sudo k3s kubectl -n cactusdb rollout status deployment/cactusdb
```

**On macOS or Windows** (in the Multipass VM):

```sh
multipass exec k3s -- sudo k3s kubectl apply -f https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/kubernetes.yaml
multipass exec k3s -- sudo k3s kubectl -n cactusdb rollout status deployment/cactusdb
multipass info k3s          # the VM's IPv4 address
```

### Step 3: open it

Open **http://&lt;server or VM address&gt;:30080**. The data is on two PersistentVolumeClaims,
kept by k3s's `local-path` storage on the node.

| To | Command (put `multipass exec k3s --` in front on macOS and Windows) |
|----|----------------------------------------------------------------------|
| See the log | `sudo k3s kubectl -n cactusdb logs -f deployment/cactusdb` |
| See which version was downloaded | `sudo k3s kubectl -n cactusdb logs deployment/cactusdb -c download` |
| See the pod | `sudo k3s kubectl -n cactusdb get pods` |

### Updating (k3s)

The pod downloads the newest release every time it starts, so updating is a restart:

```sh
sudo k3s kubectl -n cactusdb rollout restart deployment/cactusdb
sudo k3s kubectl -n cactusdb rollout status deployment/cactusdb
```

On macOS and Windows, put `multipass exec k3s --` in front of both. For a particular version, or
to go back to one, see [Settings](#settings-kubernetesyaml).

---

## 4. Kubernetes (k8s)

Any cluster: Docker Desktop's own Kubernetes, kind, minikube, AKS, EKS, GKE, OpenShift, Rancher and
others. The nodes need to reach github.com to download cactusdb.

### Step 1: kubectl, and a cluster

| System | kubectl | A cluster on this computer |
|--------|---------|----------------------------|
| Windows (PowerShell) | `winget install -e --id Kubernetes.kubectl` | Docker Desktop → *Settings* → *Kubernetes* → *Enable Kubernetes* → *Apply & restart* |
| macOS | `brew install kubectl` | The same in Docker Desktop for Mac |
| Linux | `curl -LO "https://dl.k8s.io/release/$(curl -Ls https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl" && sudo install -m 0755 kubectl /usr/local/bin/kubectl` (`arm64` in place of `amd64` on ARM) | Docker Desktop for Linux, or [k3s](#3-k3s) |

For a cluster elsewhere, use the kubeconfig its administrator or cloud console gives you.
Check that kubectl reaches it with `kubectl get nodes`. On Docker Desktop, pick it first with
`kubectl config use-context docker-desktop`.

### Step 2: deploy cactusdb (the same on Windows, macOS and Linux)

```sh
kubectl apply -f https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/kubernetes.yaml
kubectl -n cactusdb rollout status deployment/cactusdb
```

### Step 3: open it

- **Docker Desktop, kind, minikube**, or a cluster you can't reach directly:

  ```sh
  kubectl -n cactusdb port-forward svc/cactusdb 8080:8080
  ```

  Then open **http://localhost:8080** while that command runs.
- **A cluster whose nodes you can reach:** open **http://&lt;any node's address&gt;:30080**.
- **A cloud load balancer, or your own Ingress:** download the file and change the Service
  first, as in [Settings](#settings-kubernetesyaml).

| To | Command |
|----|---------|
| See the log | `kubectl -n cactusdb logs -f deployment/cactusdb` |
| See which version was downloaded | `kubectl -n cactusdb logs deployment/cactusdb -c download` |
| Back up the saved connections | `kubectl -n cactusdb cp <pod>:/opt/cactusdb/conn ./cactusdb-conn-backup -c cactusdb` (find `<pod>` with `kubectl -n cactusdb get pods`) |

### Updating (Kubernetes)

```sh
kubectl -n cactusdb rollout restart deployment/cactusdb
kubectl -n cactusdb rollout status deployment/cactusdb
```

The new pod downloads the newest release and checks it, then the old pod is replaced. The volumes
stay. To pin a version, see below.

### Settings: kubernetes.yaml

To change anything, download the file, edit it and apply it again. Applying it again also
updates a running cactusdb to the changed settings, and keeps the data:

- **Windows:** `Invoke-WebRequest https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/kubernetes.yaml -OutFile kubernetes.yaml`
- **macOS and Linux:** `curl -fLO https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/kubernetes.yaml`

Then `kubectl apply -f kubernetes.yaml` (on k3s: `sudo k3s kubectl apply -f kubernetes.yaml`).

| Setting | Where in the file |
|---------|-------------------|
| A particular version (and going back to one) | `CACTUSDB_VERSION: latest` → e.g. `1.62.58`. Without editing: `kubectl -n cactusdb set env deployment/cactusdb -c download CACTUSDB_VERSION=1.62.58` |
| Sign-in first | Remove the `#` in front of `- --remotelogin` |
| Time zone | `TZ: UTC` → e.g. `Europe/Amsterdam` |
| Port | `nodePort: 30080` (30000–32767), or `type: LoadBalancer` (k3s has a built-in one), or `type: ClusterIP` behind an Ingress |
| Storage | `storage: 1Gi` / `10Gi`; add `storageClassName: <class>` under `spec:` of a PersistentVolumeClaim for a class that isn't the default |

---

## Options for every platform

| What | Docker (`docker run`) | k3s / Kubernetes (`kubernetes.yaml`) |
|------|-----------------------|--------------------------------------|
| Sign-in first (users, e-mailed codes) | add `--remotelogin` after the image name | remove the `#` before `--remotelogin` |
| Time zone for logs and file names | `-e TZ=Europe/Amsterdam` | `TZ` |
| Another port | `-p 9000:8080` (open :9000) | `nodePort` |
| A passphrase in place of `cactus.key` | `-e CACTUSDB_PASSPHRASE=...` (the same one at every start) | add it under `env:` of the `cactusdb` container, best from a Secret |
| SQLite files to browse | `-v <folder>:/sqlite:ro`, then connect to `/sqlite/<file>` | a volume mounted at `/sqlite` |
| A particular version | `--build-arg CACTUSDB_VERSION=1.62.58` on `docker build` | `CACTUSDB_VERSION` |

**Reaching your databases:** inside a container, `localhost` is the container itself.

- **Docker:** use `host.docker.internal` for a database on the computer that runs Docker. That
  includes a database in another container that publishes its port there.
- **Kubernetes:** use the database's Service name, e.g. `postgres.db.svc.cluster.local`.
- **Anywhere:** a server's name or IP address works.

cactusdb explains this when a connection to `localhost` fails.

**Export folder:** a folder you choose in the web UI is a path *inside* the container. Only
`/opt/cactusdb/export`, and folders under it, are kept on the volume.

## Removing cactusdb

| Platform | Keeps your saved connections and exports | Deletes everything, including the data |
|----------|------------------------------------------|----------------------------------------|
| Docker | `docker rm -f cactusdb` | then also `docker volume rm cactusdb-conn cactusdb-export` |
| k3s / Kubernetes | `kubectl -n cactusdb delete deployment,service cactusdb` | `kubectl delete -f https://raw.githubusercontent.com/albievan/cactusDB/main/deploy/kubernetes.yaml` (deletes the namespace and its volumes) |

## With a copy of the repository: deploy.sh

If you clone the repository, [`deploy/deploy.sh`](../deploy/deploy.sh) does all of the above
from one settings file: build, deploy, `--status` and `--uninstall`, for `dd`, `ce` (also over
SSH), `k3s` and `k8s`. It needs bash: Linux, macOS, or WSL on Windows. It also covers host
folders, image registries and Secrets for the passphrase. See
[Deploying to Docker, k3s or Kubernetes](../README.md#deploying-to-docker-k3s-or-kubernetes--deploysh)
in the README. To update with it, download the new release into `release/` and run `--install`
again.

## Troubleshooting

| Problem | What to do |
|---------|------------|
| `docker build` fails with `404 Not Found` | That version doesn't exist: check the version number on the [releases page](https://github.com/albievan/cactusDB/releases) |
| `docker build` fails with `FAILED` from `sha256sum` | The download was damaged or changed: build again. If it keeps failing, don't use it, and open an issue |
| The update didn't change the version | Docker used its cache: build with `--no-cache`, then re-create the container (`docker rm -f` + `docker run`) |
| The pod stays in `Init:` or `Init:Error` | The node can't reach github.com. `kubectl -n cactusdb logs deployment/cactusdb -c download` shows why |
| The pod stays `Pending` | No storage: `kubectl -n cactusdb describe pvc` shows why. Set a `storageClassName` |
| The page doesn't open on port 30080 | Use `kubectl -n cactusdb port-forward svc/cactusdb 8080:8080`, or open the port in the nodes' firewall |
| *Install and restart* says it runs in a container | That's expected: update as described in your platform's section |

Tested with Docker Desktop 29 on macOS (arm64), and with Docker Desktop's Kubernetes 1.34:

- **Docker:** building from the Dockerfile's address (latest, a pinned version, and amd64 from
  an arm64 Mac), running with named volumes and with a folder on the Mac, and updating
  1.62.56 → 1.62.57 with the saved connections kept.
- **Kubernetes:** `kubernetes.yaml` applied, then pinned to 1.62.56, back to latest, and
  `rollout restart`, with the volumes kept every time.
