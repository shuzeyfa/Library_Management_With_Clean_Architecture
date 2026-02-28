package usecase

import (
	data "library/domain"
	"library/repository"
)

func AddBook(book data.Book) {
	repository.AddBook(book)
}

func RemoveBook(id int) error {
	_, err := repository.Existence(id)
	if err != nil {
		return err
	}
	repository.RemoveBook(id)
	return nil
}

func BorrowBook(bookId, memberId int) error {
	err := repository.BorrowBook(bookId, memberId)
	if err != nil {
		return err
	}
	return nil
}

func ReturnBook(bookId, memberId int) error {
	err := repository.ReturnBook(bookId, memberId)
	if err != nil {
		return err
	}
	return nil
}

func ListAvailableBook() {
	repository.ListAvailableBook()
}

func ListBorrowedeBook(memberId int) {
	repository.ListBorrowedeBook(memberId)
}

func ReserveBook(BookId, MemberId int) error {
	err := repository.ReserveBook(BookId, MemberId)
	return err
}
