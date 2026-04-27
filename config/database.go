package config

import (
	"fmt"
	"log"
	"yunnan-fengsu/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		AppConfig.DBUser,
		AppConfig.DBPassword,
		AppConfig.DBHost,
		AppConfig.DBPort,
		AppConfig.DBName,
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	log.Println("Database connected successfully")

	err = AutoMigrate()
	if err != nil {
		return fmt.Errorf("failed to auto migrate: %v", err)
	}

	err = SeedData()
	if err != nil {
		log.Printf("Warning: failed to seed data: %v", err)
	}

	return nil
}

func AutoMigrate() error {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Custom{},
		&models.Comment{},
		&models.Rating{},
		&models.Event{},
	)
	if err != nil {
		return err
	}
	log.Println("Database migration completed")
	return nil
}

func SeedData() error {
	var count int64
	DB.Model(&models.Category{}).Count(&count)
	if count > 0 {
		return nil
	}

	categories := []models.Category{
		{Name: "传统节日", Slug: "festival", Description: "云南各民族丰富多彩的传统节日", Icon: "fa-calendar", Sort: 1},
		{Name: "民族服饰", Slug: "clothing", Description: "云南25个少数民族绚丽多彩的服饰文化", Icon: "fa-tshirt", Sort: 2},
		{Name: "特色饮食", Slug: "food", Description: "云南独特的民族美食和饮食文化", Icon: "fa-utensils", Sort: 3},
		{Name: "传统建筑", Slug: "architecture", Description: "云南各民族风格各异的传统建筑", Icon: "fa-home", Sort: 4},
		{Name: "民间艺术", Slug: "art", Description: "云南丰富的民间艺术和手工艺品", Icon: "fa-palette", Sort: 5},
		{Name: "民俗礼仪", Slug: "custom", Description: "云南各民族独特的礼仪和习俗", Icon: "fa-hands", Sort: 6},
	}

	for _, cat := range categories {
		if err := DB.Create(&cat).Error; err != nil {
			return err
		}
	}

	var adminCount int64
	DB.Model(&models.User{}).Where("role = ?", "admin").Count(&adminCount)
	if adminCount == 0 {
		admin := models.User{
			Username: "admin",
			Password: "admin123",
			Email:    "admin@yunnan.com",
			Nickname: "管理员",
			Role:     "admin",
		}
		if err := DB.Create(&admin).Error; err != nil {
			return err
		}
	}

	log.Println("Database seeded successfully")
	return nil
}
