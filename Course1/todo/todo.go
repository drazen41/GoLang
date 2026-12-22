package todo

import (
	"encoding/json"
	"fmt"
	"os"
)

type ToDo struct {
	Text string `json:"text"`
}

func NewNote(title, content string) *ToDo {
	return &ToDo{

		Text: content,
	}
}
func New(content string) (ToDo, error) {
	if content == "" {
		return ToDo{}, fmt.Errorf("content is required")
	}
	return ToDo{

		Text: content,
	}, nil
}
func (todo ToDo) Display() {

	fmt.Printf("ToDo Content: %s\n", todo.Text)

}

func (n *ToDo) GetText() string {
	return n.Text
}

func (n *ToDo) SetText(content string) {
	n.Text = content
}
func (todo ToDo) Save() error {
	fileName := "todo.json"

	data, err := json.Marshal(todo)
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, data, 0644)

}
