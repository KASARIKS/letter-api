package letters

import (
	"database/sql"
	"fmt"

	"github.com/kasariks/letter_api/types"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		db: db,
	}
}

func (s *Store) GetLetter(id int) (*types.Letter, error) {
	letter := &types.Letter{}

	row := s.db.QueryRow("SELECT * FROM letters WHERE id = :id;",
		sql.Named("id", id))

	if err := row.Scan(&letter.ID, &letter.Name, &letter.IsLetter); err != nil {
		return nil, err
	}

	if letter.ID == 0 {
		return nil, fmt.Errorf("letter not found")
	}

	return letter, nil
}

func (s *Store) CreateLetter(letter *types.Letter) error {
	_, err := s.db.Exec("INSERT INTO letters (name, isLetter) VALUES (:name, :isLetter);",
		sql.Named("name", letter.Name),
		sql.Named("isLetter", letter.IsLetter))
	if err != nil {
		return err
	}

	return nil
}
