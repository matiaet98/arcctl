# Arcules cli

This readme needs some love, I don't like writing documentation.

## PortForward

### how to use

1. Create a yaml file (json also supported) following this format for defining the services you want to port forward.


```yaml
- alias: "video-search (Integration)"
  context: "cluster-bandpractice"
  namespace: "integration"
  labels:
    - key: "app"
      value: "ms-video-search"
    - key: "cluster"
      value: "ms-video-search"
  ports:
    - local: "3000"
      pod: "80"
    - local: "3001"
      pod: "8080"
- alias: "Singlestore (Integration)"
  context: "db-singlestore"
  namespace: "singlestore"
  labels:
    - key: "memsql.com/role-tier"
      value: "aggregator"
    - key: "app.kubernetes.io/instance"
      value: "singlestore-cluster-int"
    - key: "app.kubernetes.io/component"
      value: "master"
  ports:
    - local: "3306"
      pod: "3306"
- alias: "Spinnaker Deck"
  context: "ops-cicd"
  namespace: "spinnaker"
  labels:
    - key: "cluster"
      value: "spin-deck"
  ports:
    - local: "9000"
      pod: "9000"
- alias: "Spinnaker Gate"
  context: "ops-cicd"
  namespace: "spinnaker"
  labels:
    - key: "cluster"
      value: "spin-gate"
  ports:
    - local: "8084"
      pod: "8084"
- alias: "Spinnaker Igor"
  context: "ops-cicd"
  namespace: "spinnaker"
  labels:
    - key: "cluster"
      value: "spin-igor"
  ports:
    - local: "8088"
      pod: "8088"
- alias: "Spinnaker CloudDriver"
  context: "ops-cicd"
  namespace: "spinnaker"
  labels:
    - key: "cluster"
      value: "spin-clouddriver"
  ports:
    - local: "7002"
      pod: "7002"
- alias: "Spinnaker Orca"
  context: "ops-cicd"
  namespace: "spinnaker"
  labels:
    - key: "cluster"
      value: "spin-orca"
  ports:
    - local: "8083"
      pod: "8083"
```

2. Run using the file:

```bash
arcctl portforward --path ./services.yml
```

## Install

Using go:

```bash
go install github.com/matiaet98/arcctl@latest && mv "$(go env GOPATH)/bin/arcctl.git" "$(go env GOPATH)/bin/arcctl"
```

Or if you have the project locally:

```bash
git clone github.com/matiaet98/arcctl
cd arcctl
sudo make install
```


# TODO

- On the portforward command, the reconnect logic needs a review, it doesn't always reconnect.
- Add more commands!