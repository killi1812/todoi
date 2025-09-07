package repo

import (
	"encoding/json"
	"os"

	"go.uber.org/zap"
)

// TodoItem represents a single indexd todo
type TodoItem struct {
	// message todo message
	Message string
	// path to file or folder for todo
	Path string
	// startLine a starting line for todo
	StartLine int
	// endLine a starting line for todo
	//
	// -1 represents end of the file
	EndLine int
}

var Instance TodoRepo = repo{}

type TodoRepo interface {
	Save(item TodoItem) error
}

type repo struct {
	items []TodoItem
}

// Save implements TodoRepo.
func (r repo) Save(item TodoItem) error {

	zap.S().Debugf("Appending item = %+v", item)
	r.items = append(r.items, item)

	_FILE_NAME := "save.json"
	zap.S().Debugf("items length = %d", len(r.items))

	file, err := os.OpenFile(_FILE_NAME, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	//file, err := os.Open(_FILE_NAME)
	if err != nil {
		zap.S().Errorf("Failed to open file, err = %v", err)
		return err
	}
	defer file.Close()

	err = json.NewEncoder(file).Encode(r.items)
	if err != nil {
		zap.S().Errorf("Failed to encode items, err = %v", err)
		return err
	}

	return nil
}
