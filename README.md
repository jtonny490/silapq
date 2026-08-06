```
jakombaka/
├── cmd/
│   └── server/
│       └── main.go                 # or server.go — entry point shown above
│
├── internal/
│   ├── handler/                    # HTTP layer — parses requests, calls services, writes responses
│   │   ├── auth_handler.go
│   │   ├── product_handler.go
│   │   ├── cart_handler.go
│   │   └── order_handler.go
│   │
│   ├── service/                    # Business logic layer
│   │   ├── auth_service.go
│   │   ├── product_service.go
│   │   ├── cart_service.go
│   │   └── order_service.go
│   │
│   ├── repository/                 # Data access layer — talks to the DB
│   │   ├── user_repository.go
│   │   ├── product_repository.go
│   │   ├── cart_repository.go
│   │   └── order_repository.go
│   │
│   ├── model/                      # Domain structs / GORM models
│   │   ├── user.go
│   │   ├── product.go              # includes size, color, stock variants
│   │   ├── cart.go
│   │   └── order.go
│   │
│   ├── middleware/
│   │   ├── auth.go                 # JWT validation
│   │   ├── admin.go                # role check
│   │   └── cors.go
│   │
│   └── dto/                        # request/response payload structs (optional but clean)
│       ├── product_dto.go
│       ├── cart_dto.go
│       └── order_dto.go
│
├── pkg/                             # shared reusable utilities (not app-specific business logic)
│   ├── jwt/
│   │   └── jwt.go
│   ├── hash/
│   │   └── password.go
│   └── response/
│       └── response.go             # standard JSON response helpers
│
├── migrations/                      # SQL migration files
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_create_products_table.up.sql
│   └── 000002_create_products_table.down.sql
│
├── web/                             # vanilla frontend
│   ├── index.html
│   ├── css/
│   │   ├── tokens.css               # design tokens (colors, spacing, typography)
│   │   ├── base.css
│   │   └── components.css
│   ├── js/
│   │   ├── api.js                   # fetch wrapper for calling the Go API
│   │   ├── auth.js
│   │   ├── products.js
│   │   ├── cart.js
│   │   └── main.js
│   └── assets/
│       └── images/
│
├── tests/
│   ├── handler/
│   ├── service/
│   └── repository/
│
├── .env.example
├── .gitignore
├── Dockerfile                       # multi-stage build
├── docker-compose.yml               # app + postgres
├── Makefile                         # build, run, test, migrate targets
├── go.mod
├── go.sum
└── README.md
```