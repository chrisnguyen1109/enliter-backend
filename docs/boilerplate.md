```
project-root/
├── .github/                           # GitHub specific files
│   ├── workflows/                     # CI/CD workflows
│   │   ├── ci.yml
│   │   ├── lint.yml
│   │   └── deploy.yml
│   ├── PULL_REQUEST_TEMPLATE.md
│   └── ISSUE_TEMPLATE/
│
├── .vscode/                           # VS Code settings (optional)
│   ├── settings.json
│   ├── extensions.json
│   └── launch.json
│
├── cmd/                               # Application entry points
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── scheduler/
│       └── main.go
│
├── internal/                          # Application code
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   ├── presentation/
│   └── pkg/
│
├── pkg/                               # Public packages
│
├── migrations/                        # Database migrations
│   ├── 000001_create_users.up.sql
│   ├── 000001_create_users.down.sql
│   └── atlas.hcl                     # Atlas config here with migrations
│
├── configs/                           # Application configs
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
│
├── deployments/                       # Deployment configurations
│   ├── docker/
│   │   ├── api.Dockerfile
│   │   ├── worker.Dockerfile
│   │   ├── scheduler.Dockerfile
│   │   └── docker-compose.yml
│   │
│   ├── k8s/                          # Kubernetes manifests
│   │   ├── api-deployment.yaml
│   │   ├── worker-deployment.yaml
│   │   └── scheduler-deployment.yaml
│   │
│   └── heroku/                       # Heroku specific
│       └── Procfile                  # Production Procfile
│
├── tools/                             # Development tools config
│   ├── air/                          # Air live-reload configs
│   │   ├── .air-api.toml
│   │   ├── .air-worker.toml
│   │   └── .air-scheduler.toml
│   │
│   ├── .golangci.yml                 # Linter config
│   ├── commitlint.config.js          # Commit linting
│   ├── lefthook.yml                  # Git hooks
│   └── Procfile.dev                  # Local dev with Overmind/Foreman
│
├── docs/                              # Documentation
│   ├── api/
│   │   └── swagger.yaml
│   ├── architecture.md
│   ├── setup.md
│   └── contributing.md
│
├── tmp/                               # Temporary files (gitignored)
│   └── .gitkeep
│
├── .env.example                       # Environment template
├── .gitignore
├── .nvmrc                            # Node version for frontend tools
├── .tool-versions                    # asdf version manager
│
├── go.mod
├── go.sum
├── Makefile                          # Task automation
├── package.json                      # For commitlint, lefthook
├── yarn.lock
└── README.md
```
