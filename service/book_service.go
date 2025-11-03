package service

import (
	"github.com/bayusetiawan1948/belajar-go-chi/model"
)

type BookService struct {
	Model model.BookModel
}

func NewBookService(model model.BookModel) *BookService {
	return &BookService{Model: model}
}

// CREATE
func (s BookService) Create(book *model.Book) (int64, error) {
	res, err := s.Model.Create(book)
	if err != nil {
		return 0, err
	}
	return res, nil
}

// GET ALL
func (s *BookService) GetBook() ([]model.Book, error) {
	books, err := s.Model.FindAll()
	if err != nil {
		return nil, err
	}
	return books, nil
}

// GET SINGLE
func (s *BookService) GetSingleBook(id int64) (model.Book, error) {
	books, err := s.Model.FindById(id)
	if err != nil {
		return model.Book{}, err
	}
	return books, nil
}

// UPDATE
func (s *BookService) UpdateBook(id int64, book *model.Book) error {
	_, err := s.Model.FindById(id)
	if err != nil {
		return err
	}

	err = s.Model.Update(id, book)
	if err != nil {
		return err
	}
	return nil
}

// DELETE
func (s *BookService) DeleteBook(id int64) error {
	_, err := s.Model.FindById(id)
	if err != nil {
		return err
	}

	err = s.Model.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
