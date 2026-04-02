package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 🔹 Model
type User struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Email string `gorm:"unique"`
}

func main() {

	// 🔹 Load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("❌ Error loading .env file")
	}

	// 🔹 Get env values
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// 🔹 Build DSN
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port,
	)

	// 🔹 Connect DB
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ DB connection failed")
	}

	fmt.Println("✅ Database Connected")

	// 🔹 AutoMigrate
	db.AutoMigrate(&User{})

	// 🔹 CREATE (avoid duplicate)
	user1 := User{Name: "Hashin", Email: "hashin@gmail.com"}
	user2 := User{Name: "Rahul", Email: "rahul@gmail.com"}

	db.FirstOrCreate(&user1, User{Email: user1.Email})
	db.FirstOrCreate(&user2, User{Email: user2.Email})

	fmt.Println("✅ Users Created")

	// 🔹 READ
	var users []User
	db.Find(&users)
	fmt.Println("📖 All Users:", users)

	// 🔹 READ one
	var singleUser User
	result := db.First(&singleUser)
	if result.Error != nil {
		fmt.Println("❌ No user found")
		return
	}

	fmt.Println("📖 First User:", singleUser)

	// 🔹 UPDATE
	db.Model(&User{}).
		Where("id = ?", singleUser.ID).
		Update("Name", "Updated Hashin")

	fmt.Println("✏️ User Updated")

	// 🔹 DELETE
	db.Where("id = ?", singleUser.ID).Delete(&User{})

	fmt.Println("❌ User Deleted")
}
