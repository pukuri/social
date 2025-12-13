package db

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"github.com/pukuri/social/internal/store"
)

var usernames = []string{
	"alice", "bob", "charlie", "dave", "eve",
	"frank", "grace", "heidi", "ivan", "judy",
	"karl", "laura", "mike", "nancy", "oscar",
	"paul", "quinn", "rachel", "steve", "tina",
	"umar", "vera", "walt", "xena", "yves",
	"zara", "andy", "beth", "clara", "daniel",
	"emma", "fiona", "george", "hannah", "isaac",
	"julia", "kevin", "lisa", "mark", "nina",
	"oliver", "paula", "quentin", "rosa", "sam",
	"tara", "victor", "wendy", "xavier", "yolanda",
	"zach",
}

var titles = []string{
	"Go Modules Basics",
	"Docker for Beginners",
	"React Hooks Guide",
	"PostgreSQL Tuning",
	"CI/CD Pipelines",
	"Tailwind CSS Tips",
	"GCP Cost Savings",
	"OAuth in Go",
	"Next.js Routing",
	"Database Migrations",
	"Cloudflare Setup",
	"Go Performance",
	"Rails vs Django",
	"Query Optimization",
	"TypeScript Tricks",
	"Microservices Intro",
	"API Security Best Practices",
	"Frontend Deployment",
	"Caching Strategies",
	"Portfolio Projects",
}
var contents = []string{
	"Master Go modules for dependency management in modern projects.",
	"Containerize apps easily with Docker for consistent deploys.",
	"Simplify state with React hooks in functional components.",
	"Boost PostgreSQL speed via index tweaks and query analysis.",
	"Automate builds and tests with GitHub Actions CI/CD.",
	"Style faster using Tailwind's utility classes and purging.",
	"Cut GCP bills by rightsizing VMs and using preemptibles.",
	"Secure APIs with OAuth2 flows in Go handlers.",
	"Handle dynamic routes cleanly in Next.js pages.",
	"Run safe schema changes with Django migrations.",
	"Protect sites via Cloudflare's WAF and caching rules.",
	"Profile Go apps to slash CPU and memory usage.",
	"Compare Rails rapid prototyping vs Django's batteries-included.",
	"Rewrite slow queries for 10x database performance gains.",
	"Leverage TypeScript generics for type-safe React props.",
	"Scale services with gRPC and Kubernetes orchestration.",
	"Guard endpoints using JWT validation and rate limiting.",
	"Deploy React apps to Vercel for instant scaling.",
	"Implement Redis caching to cut DB load by 80%.",
	"Build standout portfolios with Go backends and React fronts.",
}
var tags = []string{
	"golang", "docker", "react", "postgres", "cicd", "tailwind", "gcp", "oauth", "nextjs", "migrations", "cloudflare",
	"performance", "rails", "django", "typescript", "microservices", "security", "deployment", "caching", "portfolio",
}
var comments = []string{
	"Great intro to Go modules!", "Docker tips saved my day.", "Hooks make React so clean.",
	"Postgres tuning worked perfectly.", "CI/CD setup is spot on.", "Tailwind speeds up styling.",
	"GCP cost hacks are gold.", "OAuth guide is clear.", "Next.js routing simplified.",
	"Migrations without downtime!", "Cloudflare boosted my site.", "Performance gains impressive.",
	"Rails vs Django debate fun.", "Query optimization tips helped.", "TypeScript in React rocks.",
	"Microservices intro is solid.", "Security practices essential.", "Deployment was seamless.",
	"Caching reduced my latency.", "Portfolio ideas inspiring.",
}

func Seed(store store.Storage) {
	ctx := context.Background()

	users := generateUsers(100)
	for _, user := range users {
		if err := store.Users.Create(ctx, user); err != nil {
			log.Println("Error creating user: ", err)
			return
		}
	}

	posts := generatePosts(200, users)
	for _, post := range posts {
		if err := store.Posts.Create(ctx, post); err != nil {
			log.Println("Error creating post: ", err)
			return
		}
	}

	comments := generateComments(300, users, posts)
	for _, comment := range comments {
		if err := store.Comments.Create(ctx, comment); err != nil {
			log.Println("Error creating comment: ", err)
			return
		}
	}

	log.Println("seeding complete")
}

func generateUsers(num int) []*store.User {
	users := make([]*store.User, num)

	for i := 0; i < num; i++ {
		users[i] = &store.User{
			Username: usernames[i%len(usernames)] + fmt.Sprintf("%d", i),
			Email:    usernames[i%len(usernames)] + fmt.Sprintf("%d", i) + "@mail.com",
			Password: "123123",
		}
	}

	return users
}

func generatePosts(num int, users []*store.User) []*store.Post {
	posts := make([]*store.Post, num)
	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]

		posts[i] = &store.Post{
			UserID:  user.ID,
			Title:   titles[rand.Intn(len(titles))],
			Content: titles[rand.Intn(len(contents))],
			Tags: []string{
				tags[rand.Intn(len(tags))],
				tags[rand.Intn(len(tags))],
			},
		}
	}

	return posts
}

func generateComments(num int, users []*store.User, posts []*store.Post) []*store.Comment {
	cms := make([]*store.Comment, num)
	for i := 0; i < num; i++ {
		cms[i] = &store.Comment{
			PostID:  posts[rand.Intn(len(posts))].ID,
			UserID:  users[rand.Intn(len(users))].ID,
			Content: comments[rand.Intn(len(comments))],
		}
	}

	return cms
}
