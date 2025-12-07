# Hooker

Simple webhook handler that executes commands on the host system based on incoming HTTP requests.

## Features

- 🚀 Simple GET-based webhook endpoints
- 🔐 Token-based authentication
- 📝 Command templating with placeholders
- 📊 Logging to file and stdout
- ⚙️ YAML configuration
- 🎯 Multiple webhook configurations

## Installation

### Build from source

```bash
# Clone the repository
git clone https://github.com/devxpro/hooker.git
cd hooker

# Build the application
./build.sh

# For Linux deployment
./build.sh linux
```

## Configuration

Create a `config.yaml` file based on `config.example.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: "8080"

logging:
  file_path: "./logs/hooker.log"
  level: "info"

webhooks:
  - token: "deploy-frontend"
    description: "Deploy frontend application"
    command: "cd /var/www/frontend && docker compose up -d --build"
```

### Configuration Options

- **server.host**: Server bind address (default: "0.0.0.0")
- **server.port**: Server port (default: "8080")
- **logging.file_path**: Path to log file
- **logging.level**: Log level (info, error)
- **webhooks**: Array of webhook configurations
  - **token**: Unique token for the webhook
  - **description**: Human-readable description
  - **command**: Shell command to execute (supports placeholders)

### Command Placeholders

Use `{{parameter}}` syntax in commands to inject query parameters:

```yaml
webhooks:
  - token: "deploy-service"
    command: "cd /var/www/{{project}} && docker compose up -d {{service}}"
```

## Usage

### Start the server

```bash
# Using default config.yaml
./bin/hooker

# Using custom config
./bin/hooker -config /path/to/config.yaml
```

### Trigger webhooks

```bash
# Simple webhook call
curl http://localhost:8080/webhook/deploy-frontend

# With parameters
curl "http://localhost:8080/webhook/deploy-service?project=myapp&service=api"

# Health check
curl http://localhost:8080/health
```

## Examples

### Deploy Docker application

```yaml
- token: "deploy-app"
  command: "cd /var/www/app && docker compose pull && docker compose up -d"
```

```bash
curl http://localhost:8080/webhook/deploy-app
```

### Restart specific service

```yaml
- token: "restart-service"
  command: "cd /var/www/{{app}} && docker compose restart {{service}}"
```

```bash
curl "http://localhost:8080/webhook/restart-service?app=backend&service=api"
```

### Database backup

```yaml
- token: "backup-db"
  command: "docker compose exec -T postgres pg_dump -U {{user}} {{database}} > /backups/db_$(date +%Y%m%d).sql"
```

```bash
curl "http://localhost:8080/webhook/backup-db?user=admin&database=mydb"
```

### Git pull and rebuild

```yaml
- token: "git-deploy"
  command: "cd {{path}} && git pull origin {{branch}} && docker compose build && docker compose up -d"
```

```bash
curl "http://localhost:8080/webhook/git-deploy?path=/var/www/app&branch=main"
```

## Logging

Logs are written to both the specified log file and stdout. Each webhook request and command execution is logged with:

- Timestamp
- Token used
- Parameters received
- Command executed
- Execution result (success/failure)
- Command output

Example log entry:
```
[INFO] 2024/12/07 14:30:45 Webhook request received - Token: deploy-app, Params: map[]
[INFO] 2024/12/07 14:30:50 Command executed successfully at 2024-12-07 14:30:50
Command: cd /var/www/app && docker compose up -d
Output:
[+] Running 3/3
 ✔ Container app-db-1   Started
 ✔ Container app-api-1  Started
```

## Security Considerations

⚠️ **Important Security Notes:**

1. **Token Security**: Keep your tokens secret and use strong, random values
2. **Command Injection**: Be careful with user-provided parameters
3. **Access Control**: Run the application with appropriate user permissions
4. **Network Security**: Consider using a reverse proxy with HTTPS
5. **Firewall**: Restrict access to the webhook port

## Systemd Service

Create `/etc/systemd/system/hooker.service`:

```ini
[Unit]
Description=Hooker Webhook Handler
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/hooker
ExecStart=/opt/hooker/bin/hooker -config /opt/hooker/config.yaml
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl enable hooker
sudo systemctl start hooker
sudo systemctl status hooker
```

## License

MIT

