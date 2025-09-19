package services

import (
	"errors"

	"my-gin-app/internal/app/models"
	"my-gin-app/pkg/database"

	"gorm.io/gorm"
)

// RegisterUserInput defines the input for user registration.
type RegisterUserInput struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	// In a real application, you would have a password field.
	// Password string `json:"password" binding:"required,min=8"`
}

// Register creates a new user.
func Register(input RegisterUserInput) (*models.User, error) {
	// 1. Check if user already exists
	var existingUser models.User
	err := database.DB.Where("email = ?", input.Email).First(&existingUser).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		// A real database error occurred
		return nil, err
	}
	if existingUser.ID != 0 {
		return nil, errors.New("email already exists")
	}

	// 2. In a real application, you would hash the password here.
	// hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	// if err != nil {
	// 	 return nil, err
	// }

	// 3. Create user object
	user := models.User{
		Name:  input.Name,
		Email: input.Email,
		// Password: string(hashedPassword),
	}

	// 4. Save to database
	if err := database.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	// 5. In a real application, you might send a welcome email here.

	return &user, nil
}

// GetAllUsers retrieves all users from the database.
func GetAllUsers() ([]models.User, error) {
	var users []models.User
	if err := database.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}