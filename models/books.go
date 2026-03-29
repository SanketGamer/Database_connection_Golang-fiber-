package models


import 	(
	"gorm.io/gorm"
)

type Books struct{
	ID   uint `grom:"primary key;autoIncrement" json:id"`
	Author  *string `json:"author"`
	Title   *string `json:"title"`
	Publisher  *string `json:"publisher"`
}

//migrating = keeping your database schema in sync with your code over time
func MigrateBooks(db *gorm.DB) error{
	err:= db.AutoMigrate(&Books{})
	return err
}