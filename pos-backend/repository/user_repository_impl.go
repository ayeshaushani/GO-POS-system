 package repository

// import (
//     "gorm.io/gorm"
//     "pos-backend/models"
// )

// type userRepositoryImpl struct {
//     db *gorm.DB
// }

// func NewUserRepository(db *gorm.DB) UserRepository {
//     return &userRepositoryImpl{db: db}
// }

// func (r *userRepositoryImpl) Save(user *models.User) error {
//     return r.db.Create(user).Error
// }
// func (r *UserRepositoryImpl) FindByEmail(email string) (*models.User, error) {
//     var user models.User
//     err := r.DB.Where("email = ?", email).First(&user).Error
//     return &user, err
// }
