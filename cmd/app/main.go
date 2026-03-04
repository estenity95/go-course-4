package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/estenity95/go-course-4/internal/config"
	"github.com/estenity95/go-course-4/internal/db"
	"github.com/estenity95/go-course-4/internal/model"
	"github.com/estenity95/go-course-4/internal/repository"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	sqlDB, err := db.NewSQLDB(ctx, cfg)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	defer sqlDB.Close()

	sqlRepo := repository.NewSQLUserRepository(sqlDB)

	// Task 2.
	users, err := sqlRepo.ListUsers(ctx)
	if err != nil {
		log.Fatalf("list users: %v", err)
	}
	fmt.Printf("initial users count: %d\n", len(users))

	// Task 4.
	userEmail := fmt.Sprintf("demo_%d@example.com", time.Now().UnixNano())
	newUser, err := sqlRepo.CreateUser(ctx, "Demo User", userEmail, 1000)
	if err != nil {
		log.Fatalf("create user: %v", err)
	}
	fmt.Printf("created user with ID=%d\n", newUser.ID)

	// Task 3
	userByEmail, err := sqlRepo.GetByEmail(ctx, userEmail)
	if err != nil {
		log.Fatalf("get by email: %v", err)
	}
	fmt.Printf("selected by email: id=%d, name=%s\n", userByEmail.ID, userByEmail.Name)

	// Task 5
	updatedUser, err := sqlRepo.UpdateUserName(ctx, userByEmail.ID, "Updated Demo User")
	if err != nil {
		log.Fatalf("update user: %v", err)
	}
	fmt.Printf("updated user: id=%d, name=%s\n", updatedUser.ID, updatedUser.Name)

	// Task 6
	secondUserEmail := fmt.Sprintf("receiver_%d@example.com", time.Now().UnixNano())
	secondUser, err := sqlRepo.CreateUser(ctx, "Receiver User", secondUserEmail, 500)
	if err != nil {
		log.Fatalf("create receiver: %v", err)
	}
	if err := sqlRepo.TransferBalanceTx(ctx, newUser.ID, secondUser.ID, 100); err != nil {
		log.Fatalf("transfer transaction: %v", err)
	}
	fmt.Printf("transaction transfer completed: from=%d to=%d amount=100\n", newUser.ID, secondUser.ID)

	// Task 7
	gormDB, err := db.NewGORM(sqlDB)
	if err != nil {
		log.Fatalf("create gorm db: %v", err)
	}

	gormRepo := repository.NewGORMUserRepository(gormDB)
	gormUser := model.User{
		Name:    "GORM User",
		Email:   fmt.Sprintf("gorm_%d@example.com", time.Now().UnixNano()),
		Balance: 777,
	}
	if err := gormRepo.Create(ctx, &gormUser); err != nil {
		log.Fatalf("gorm create: %v", err)
	}
	fmt.Printf("gorm created user ID=%d\n", gormUser.ID)

	readBack, err := gormRepo.GetByID(ctx, gormUser.ID)
	if err != nil {
		log.Fatalf("gorm get by id: %v", err)
	}
	fmt.Printf("gorm read user name=%s\n", readBack.Name)

	if err := gormRepo.UpdateName(ctx, gormUser.ID, "GORM Updated"); err != nil {
		log.Fatalf("gorm update: %v", err)
	}

	if err := gormRepo.Delete(ctx, gormUser.ID); err != nil {
		log.Fatalf("gorm delete: %v", err)
	}
	fmt.Println("gorm CRUD completed")

	finalUsers, err := sqlRepo.ListUsers(ctx)
	if err != nil {
		log.Fatalf("list final users: %v", err)
	}
	fmt.Printf("final users count: %d\n", len(finalUsers))
}
