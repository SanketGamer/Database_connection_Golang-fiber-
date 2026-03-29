package main

//go mod tidy is like npm i --- install all packages what u need or u defined but not import
import (
	"database_conn/models"
	"database_conn/stroage"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

type Book struct {
	//why we use json because json not understand golang like javascript do thats why we defined json in golang like `json:"firstname"`
	//now we send the post req in small author.....
	Author    string `json:"author"`
	Title     string `json:"title"`
	Publisher string `json:"publisher"`
}

type Repository struct {
	//gorm means it give me availability to interact the database
	DB *gorm.DB
}

func (r *Repository) CreateBooks(context *fiber.Ctx) error {
	//fibre level of abstraction background working with res,req\
	//with help of context we can access to the body then use bodyparser into book formate
	//so on own fibre do also encoding the body
	book := Book{}
	err := context.BodyParser(&book)
	if err != nil {
		context.Status(http.StatusUnprocessableEntity).JSON(
			&fiber.Map{"message": "Req failed"},
		)
		return err
	}
	err = r.DB.Create(&book).Error
	if err != nil {
		context.Status(http.StatusBadRequest).JSON(
			&fiber.Map{"message": "not able to create book"},
		)
		return err
	}
	context.Status(http.StatusOK).JSON(&fiber.Map{"Message": "book  has been added"})
	return nil
}

func (r *Repository) GetBooks(context *fiber.Ctx) error {
	bookModels := &[]models.Books{}
	err := r.DB.Find(bookModels).Error
	if err != nil {
		context.Status(http.StatusBadRequest).JSON(
			&fiber.Map{"message": "cloud not get books"},
		)
		return err
	}
	context.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "books fetched sucessfully",
		"data":    bookModels,
	})
	return nil
}

func (r *Repository) DeleteBook(context *fiber.Ctx) error {
	bookModel := models.Books{}
	id := context.Params("id")
	if id == "" {
		context.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "id can not be empty",
		})
		return nil
	}
	err := r.DB.Delete(bookModel, id)
	if err != nil {
		context.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "could not delete the book",
		})
		return err.Error
	}
	context.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Books deleted successfully",
	})
	return nil
}

func (r *Repository) GetbookById(context *fiber.Ctx) error {
	id := context.Params("id")
	BookModel := &models.Books{}
	if id == "" {
		context.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"Message": "id can not be empty",
		})
		return nil
	}
	fmt.Println("the id is", id)
	err := r.DB.Where("id = ?", id).First(BookModel).Error
	if err != nil {
		context.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "could not get the book",
		})
		return err
	}
	context.Status(http.StatusOK).JSON(&fiber.Map{"message": "book id fetched successfully", "data": BookModel})
	return nil
}

func (r *Repository) SetupRoutes(app *fiber.App) {
	api := app.Group("/api")
	api.Post("/create_books", r.CreateBooks)
	api.Delete("delete_book/:id", r.DeleteBook)
	api.Get("/get_books/:", r.GetbookById)
	api.Get("/books", r.GetBooks)
}

func main() {
	//Load - read your .env files and load them in env process
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal(err)
	}
	config := &stroage.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		Password: os.Getenv("DB_PASS"),
		User:     os.Getenv("DB_USER"),
		SSLMode:  os.Getenv("DB_SSL"),
		DBName:   os.Getenv("DB_NAME"),
	}
	db, err := stroage.NewConnection(config)
	if err != nil {
		log.Fatal("cloud not load to the  database")
	}
	err = models.MigrateBooks(db)
	if err != nil {
		log.Fatal("cloud not migrate db")
	}

	r := Repository{
		DB: db,
	}

	app := fiber.New()
	r.SetupRoutes(app)
	app.Listen(":8080")

}
