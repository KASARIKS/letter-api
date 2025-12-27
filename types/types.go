package types

type LetterStore interface {
	GetLetter(id int) (*Letter, error)
	CreateLetter(letter *Letter) error
}

type Letter struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	IsLetter bool   `json:"isLetter"`
}

type CreateLetterPayload struct {
	Name     string `json:"name"`
	IsLetter bool   `json:"isLetter"`
}
