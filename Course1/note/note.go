package note

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func NewNote(title, content string) *Note {
	return &Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}
}
func New(title, content string) (Note, error) {
	if title == "" || content == "" {
		return Note{}, fmt.Errorf("title and content are required")
	}
	return Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}, nil
}
func (note Note) Display() {
	fmt.Printf("Note Title: %s\n", note.Title)
	fmt.Printf("Note Content: %s\n", note.Content)
	fmt.Printf("Created At: %s\n", note.CreatedAt.Format(time.RFC1123))
}
func (n *Note) GetTitle() string {
	return n.Title
}
func (n *Note) GetContent() string {
	return n.Content
}
func (n *Note) SetTitle(title string) {
	n.Title = title
}
func (n *Note) SetContent(content string) {
	n.Content = content
}
func (note Note) Save() error {
	fileName := strings.ReplaceAll(note.Title, " ", "_")
	fileName = strings.ToLower(fileName) + ".json"
	data, err := json.Marshal(note)
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, data, 0644)

}
