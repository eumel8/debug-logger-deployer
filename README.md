# Debug Logger Deployer

A Go program that creates and manages Kubernetes resources for a debug logger system based on configurable YAML settings.

## Features

- Creates Service, Deployment, ClusterOutput, and ClusterFlow resources
- Configurable via YAML file
- Can create or delete resources
- Supports both in-cluster and external kubeconfig authentication

## Usage

### Build the program

```bash
go build -o debug-logger-deployer
```

### Command-line options

```bash
./debug-logger-deployer [OPTIONS]

Options:
  -config string
        Path to configuration file (default "config.yaml")
  -delete
        Delete resources instead of creating them
  -kubeconfig string
        Path to kubeconfig file (default: ~/.kube/config)
```

### Configuration

Create a `config.yaml` file with the following structure:

```yaml
metadata:
  name: debug-receiver
  namespace: logging-system

service:
  port: 8080
  targetPort: receiver

deployment:
  image: fluent/fluent-bit:4.0.10
  args:
    - "-i"
    - "http"
    - "-p"
    - "port=8080"
    - "-p"
    - "buffer_max_size=32M"
    - "-p"
    - "buffer_chunk_size=4M"
    - "-o"
    - "stdout"

clusterOutput:
  endpoint: http://debug-receiver.logging-system:8080/bm4xops

clusterFlow:
  namespaces:
    - capi-system
    - capm3-system
    - bmo-system
```

### Examples

Create resources:
```bash
./debug-logger-deployer -config config.yaml
```

Delete resources:
```bash
./debug-logger-deployer -config config.yaml -delete
```

Use custom kubeconfig:
```bash
./debug-logger-deployer -config config.yaml -kubeconfig /path/to/kubeconfig
```

## Resources Created

The program creates the following Kubernetes resources:

1. **Service**: Exposes the debug receiver on port 8080
2. **Deployment**: Runs fluent-bit container to receive HTTP logs
3. **ClusterOutput**: Defines the logging output configuration
4. **ClusterFlow**: Routes logs from specified namespaces to the output

## Security

The deployment includes security contexts with:
- Non-root user execution
- Read-only root filesystem
- Dropped capabilities
- No privilege escalation

## Dependencies

- kubernetes/client-go
- gopkg.in/yaml.v2
