// cmd/seed/main.go — development seeder
// Usage: go run ./cmd/seed
//
// Upserts the three default roles and three seed users, then assigns roles.
// Safe to re-run: all statements use ON CONFLICT … DO UPDATE / DO NOTHING.
package main

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/database"
)

// ─── Permission catalog ───────────────────────────────────────────────────────
//
// Format: resource:action
//
// user    read | create | update | delete
// profile read | update | delete
// role    read | create | update | delete | assign
//
// Special: "*" — wildcard, bypasses every permission check (superadmin only)
// ─────────────────────────────────────────────────────────────────────────────

type roleSeed struct {
	name        string
	permissions []string
}

type userSeed struct {
	name     string
	email    string
	password string
	roleName string
}

var roleSeedData = []roleSeed{
	{
		name:        "superadmin",
		permissions: []string{"*"},
	},
	{
		name: "manager",
		permissions: []string{
			"user:read",
			"user:create",
			"user:update",
			"profile:read",
			"profile:update",
			"role:read",
			"role:assign",
		},
	},
	{
		name: "user",
		permissions: []string{
			"user:read",
			"profile:read",
			"profile:update",
			"profile:delete",
		},
	},
}

var userSeedData = []userSeed{
	{
		name:     "Super Admin",
		email:    "superadmin@example.com",
		password: "SuperAdmin@123",
		roleName: "superadmin",
	},
	{
		name:     "Manager",
		email:    "manager@example.com",
		password: "Manager@123",
		roleName: "manager",
	},
	{
		name:     "Regular User",
		email:    "user@example.com",
		password: "User@1234",
		roleName: "user",
	},
}

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("seed: connect postgres: %v", err)
	}
	defer db.Close()

	// ── 1. Upsert roles ──────────────────────────────────────────────────────
	roleIDs := make(map[string]string, len(roleSeedData))
	for _, r := range roleSeedData {
		var id string
		if err := db.QueryRow(ctx,
			`INSERT INTO roles (id, name, permissions, created_at, updated_at)
			 VALUES ($1, $2, $3, NOW(), NOW())
			 ON CONFLICT (name) DO UPDATE
			     SET permissions = EXCLUDED.permissions,
			         updated_at  = NOW()
			 RETURNING id`,
			uuid.New().String(), r.name, r.permissions,
		).Scan(&id); err != nil {
			log.Fatalf("seed: upsert role %q: %v", r.name, err)
		}
		roleIDs[r.name] = id
		log.Printf("seed: role %-12s  id=%s  perms=%v", r.name, id, r.permissions)
	}

	// ── 2. Upsert users ──────────────────────────────────────────────────────
	for _, u := range userSeedData {
		hashed, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("seed: hash password for %q: %v", u.email, err)
		}

		var userID string
		if err := db.QueryRow(ctx,
			`INSERT INTO users (id, name, email, password, role, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
			 ON CONFLICT (email) DO UPDATE
			     SET name       = EXCLUDED.name,
			         password   = EXCLUDED.password,
			         role       = EXCLUDED.role,
			         updated_at = NOW()
			 RETURNING id`,
			uuid.New().String(), u.name, u.email, string(hashed), u.roleName,
		).Scan(&userID); err != nil {
			log.Fatalf("seed: upsert user %q: %v", u.email, err)
		}
		log.Printf("seed: user %-25s  id=%s", u.email, userID)

		// ── 3. Assign role ───────────────────────────────────────────────────
		roleID, ok := roleIDs[u.roleName]
		if !ok {
			log.Fatalf("seed: role %q not found for user %q", u.roleName, u.email)
		}
		if _, err := db.Exec(ctx,
			`INSERT INTO user_roles (user_id, role_id)
			 VALUES ($1, $2)
			 ON CONFLICT DO NOTHING`,
			userID, roleID,
		); err != nil {
			log.Fatalf("seed: assign role %q to %q: %v", u.roleName, u.email, err)
		}
		log.Printf("seed: assigned role %-12s → %s", u.roleName, u.email)
	}

	log.Println("seed: done ✓")
}
