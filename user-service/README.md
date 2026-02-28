# User Service — Al-Mizan

Microservice de gestion des profils utilisateurs, écrit en **Go 1.22** avec le framework **Gin**.

## Architecture

```
user-service/
├── cmd/server/main.go         # Point d'entrée
├── internal/
│   ├── config/                # Chargement de la configuration (env)
│   ├── database/              # Connexion PostgreSQL + migrations
│   ├── models/                # Structs : Profile, OE, SC, CommissionMember
│   ├── dto/                   # Request / Response DTOs
│   ├── repository/            # Couche d'accès aux données (SQL)
│   ├── handlers/              # Contrôleurs HTTP (Gin handlers)
│   ├── middleware/            # Auth gateway, CORS, logger, recovery
│   ├── router/                # Définition des routes
│   └── client/                # Client HTTP vers auth-service
├── Dockerfile                 # Build multi-stage (Alpine)
├── .env.example               # Template variables d'env
└── go.mod
```

## Endpoints

### Public
| Méthode | Route              | Description            |
|---------|--------------------|------------------------|
| GET     | /users/health      | Health check           |

### Authentifié (via Gateway)
| Méthode | Route                | Description                          |
|---------|----------------------|--------------------------------------|
| POST    | /users/profile       | Créer un profil (appelé par auth-svc)|
| GET     | /users/profile/me    | Mon profil                           |
| PUT     | /users/profile/me    | Modifier mon profil                  |
| GET     | /users/profile/:id   | Profil par ID (self ou admin)        |
| GET     | /users/oe/profile    | Mon profil OE                        |
| PUT     | /users/oe/profile    | Modifier mon profil OE               |
| GET     | /users/sc/profile    | Mon profil SC                        |
| PUT     | /users/sc/profile    | Modifier mon profil SC               |
| GET     | /users/commission/me | Mes appartenances commission         |

### Admin uniquement
| Méthode | Route                          | Description                   |
|---------|--------------------------------|-------------------------------|
| GET     | /users/admin/list              | Liste paginée des utilisateurs|
| GET     | /users/admin/search?q=...      | Recherche par nom/email       |
| GET     | /users/admin/:id               | Détail complet d'un user      |
| PUT     | /users/admin/:id/verify        | Vérifier / dé-vérifier        |
| PUT     | /users/admin/:id/role          | Changer le rôle               |
| DELETE  | /users/admin/:id               | Désactiver un utilisateur     |
| GET     | /users/admin/oe/:id            | Profil OE d'un utilisateur    |
| GET     | /users/admin/sc/:id            | Profil SC d'un utilisateur    |
| POST    | /users/admin/commission        | Ajouter un membre commission  |
| GET     | /users/admin/commission?type=  | Lister par type de commission |
| PUT     | /users/admin/commission/:id    | Modifier un membre            |
| DELETE  | /users/admin/commission/:id    | Supprimer un membre           |

## Variables d'environnement

| Variable      | Défaut                        | Description                  |
|---------------|-------------------------------|------------------------------|
| PORT          | 3002                          | Port du serveur              |
| ENVIRONMENT   | development                   | Environnement                |
| LOG_LEVEL     | debug                         | Niveau de log                |
| DB_HOST       | localhost                     | Hôte PostgreSQL              |
| DB_PORT       | 5432                          | Port PostgreSQL              |
| DB_USER       | admin                         | Utilisateur DB               |
| DB_PASSWORD   | admin123                      | Mot de passe DB              |
| DB_NAME       | almizan_users                 | Nom de la base               |
| DB_SSLMODE    | disable                       | Mode SSL PostgreSQL          |
| AUTH_SVC_URL  | http://localhost:3001          | URL du service d'auth        |

## Lancement

### Docker Compose (depuis la racine du repo)
```bash
docker-compose up --build user-service
```

### En local (Go installé)
```bash
cd user-service
cp .env.example .env   # ajuster les valeurs
go run ./cmd/server
```

## Base de données

Le service crée automatiquement :
- La base `almizan_users` si elle n'existe pas
- Les 4 tables : `profiles`, `operateurs_economiques`, `services_contractants`, `commission_members`
- Les index et triggers nécessaires

Le **profile.id** est le même UUID que celui du service auth (pas d'auto-génération).
