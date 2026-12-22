package note

import "time"

type Note struct {
	Title     string
	Content   string
	CreatedAt time.Time
}

func NewNote(title, content string) *Note {
	return &Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}
}
func New(title, content string) Note {
	return Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}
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
