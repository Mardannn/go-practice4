package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// User — структура для таблицы users
type User struct {
	ID      int     `db:"id"`
	Name    string  `db:"name"`
	Email   string  `db:"email"`
	Balance float64 `db:"balance"`
}

func main() {
	// Подключение к базе данных
	db, err := sqlx.Open("postgres", "host=localhost port=5432 user=postgres password=1234 dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatalln("Ошибка подключения:", err)
	}
	defer db.Close()

	// Проверяем, что соединение работает
	if err := db.Ping(); err != nil {
		log.Fatalln("Не удалось подключиться к базе:", err)
	}

	// Настраиваем пул подключений
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	fmt.Println("✅ Подключение к базе успешно!")

	// Пример: добавляем нового пользователя
	newUser := User{Name: "Diana", Email: "diana@example.com", Balance: 800.00}
	err = InsertUser(db, newUser)
	if err != nil {
		log.Println("Ошибка вставки:", err)
	}

	// Получаем всех пользователей
	users, err := GetAllUsers(db)
	if err != nil {
		log.Println("Ошибка получения:", err)
	}

	fmt.Println("\n📋 Список пользователей:")
	for _, u := range users {
		fmt.Printf("%d | %s | %s | %.2f\n", u.ID, u.Name, u.Email, u.Balance)
	}

	// Перевод денег: от Alice к Bob
	err = TransferBalance(db, 1, 2, 100)
	if err != nil {
		log.Println("Ошибка перевода:", err)
	} else {
		fmt.Println("\n💸 Перевод 100.00 от Alice к Bob выполнен!")
	}
}

// --- CRUD функции ---

func InsertUser(db *sqlx.DB, user User) error {
	query := `INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`
	_, err := db.NamedExec(query, user)
	return err
}

func GetAllUsers(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT * FROM users")
	return users, err
}

func GetUserByID(db *sqlx.DB, id int) (User, error) {
	var user User
	err := db.Get(&user, "SELECT * FROM users WHERE id=$1", id)
	return user, err
}

// --- Транзакция для перевода денег ---
func TransferBalance(db *sqlx.DB, fromID int, toID int, amount float64) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}

	var fromBalance float64
	err = tx.Get(&fromBalance, "SELECT balance FROM users WHERE id=$1", fromID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("отправитель не найден")
	}

	if fromBalance < amount {
		tx.Rollback()
		return fmt.Errorf("недостаточно средств")
	}

	// уменьшаем баланс отправителя
	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id=$2", amount, fromID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// увеличиваем баланс получателя
	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id=$2", amount, toID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// фиксируем изменения
	if err = tx.Commit(); err != nil {
		tx.Rollback()
		return err
	}

	return nil
}
