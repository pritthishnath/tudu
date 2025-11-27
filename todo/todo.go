// Package todo provides todo item management functionality
package todo

import (
	"encoding/json"
	"os"
)

// Item represents a single todo item
type Item struct {
	ID    int
	Title string
	Done  bool
}

// List manages a collection of todo items
type List struct {
	Name  string `json:"Name"`
	Items []Item `json:"Items"`
}

// Global map to store all todo lists
var lists = make(map[string]*List)

const dataFilePath = ".tudu-todos.json"

// NewList creates a new todo list with a name
func NewList(name string) *List {
	loadFromFile()

	if existingList, exists := lists[name]; exists {
		return existingList
	}

	list := &List{
		Name:  name,
		Items: make([]Item, 0),
	}
	lists[name] = list
	saveToFile()
	return list
}

// GetList retrieves an existing todo list by name
func GetList(name string) (*List, bool) {
	loadFromFile()
	list, exists := lists[name]
	return list, exists
}

// GetAllLists returns all existing todo lists
func GetAllLists() map[string]*List {
	loadFromFile()
	return lists
}

// saveToFile saves all lists to JSON file
func saveToFile() error {
	jsonData, err := json.MarshalIndent(lists, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(dataFilePath, jsonData, 0644)
	if err != nil {
		return err
	}
	return nil
}

// loadFromFile loads all lists from JSON file
func loadFromFile() error {
	data, err := os.ReadFile(dataFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var fileData map[string]*List
	if err := json.Unmarshal(data, &fileData); err != nil {
		return err
	}

	// Initialize Items slice if it's nil
	for _, list := range fileData {
		if list.Items == nil {
			list.Items = make([]Item, 0)
		}
	}

	lists = fileData
	return nil
}

// Add adds a new todo item
func (l *List) Add(title string) *Item {
	item := Item{
		ID:    len(l.Items) + 1,
		Title: title,
		Done:  false,
	}
	l.Items = append(l.Items, item)
	saveToFile()
	return &item
}

// GetAll returns all todo items
func (l *List) GetAll() []Item {
	return l.Items
}

// MarkDone marks a todo item as completed
func (l *List) MarkDone(id int) bool {
	for i, item := range l.Items {
		if item.ID == id {
			l.Items[i].Done = true
			saveToFile()
			return true
		}
	}
	return false
}

// GetName returns the list name
func (l *List) GetName() string {
	return l.Name
}
