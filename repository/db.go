package repository

import (
	"errors"
	"fmt"
	data "library/domain"
	"time"
)

var library = NewLibrary()

func NewLibrary() *data.Library {
	library := &data.Library{
		Books:          make(map[int]data.Book),
		Member:         make(map[int]data.Member),
		RequestHandler: make(chan data.ReservationRequestType, 50),
	}

	library.Member[1] = data.Member{
		Id:   1,
		Name: "Huzeyfa",
	}
	library.Member[2] = data.Member{
		Id:   2,
		Name: "tempo",
	}

	go func() {
		for req := range library.RequestHandler {
			err := func(bookId, memberId int) error {
				book, ok := library.Books[bookId]

				if !ok {
					return errors.New("invalid Book Id")
				}

				book.Status = data.BookReserved
				book.ReservedBy = memberId
				book.ReservedUntil = time.Now().Add(5 * time.Second)
				library.Books[bookId] = book

				// Auto-release timer
				go func(bID, mID int) {
					time.Sleep(5 * time.Second)
					library.Mu.Lock()
					defer library.Mu.Unlock()

					b, ok := library.Books[bID]
					if ok && b.Status == data.BookReserved && b.ReservedBy == mID {
						b.Status = data.BookAvailable
						b.ReservedBy = 0
						library.Books[bID] = b
					}
				}(bookId, memberId)

				return nil
			}(req.BookId, req.MemberId)
			req.Reply <- err
		}
	}()

	return library
}

func tryReservation(BookId, MemberId int) error {

	book, ok := library.Books[BookId]

	if !ok {
		return errors.New("invalid Book Id")
	}

	book.Status = data.BookReserved
	book.ReservedBy = MemberId
	book.ReservedUntil = time.Now().Add(5 * time.Second)
	library.Books[BookId] = book

	// Auto-release timer
	go func(bID, mID int) {
		time.Sleep(5 * time.Second)
		library.Mu.Lock()
		defer library.Mu.Unlock()

		b, ok := library.Books[bID]
		if ok && b.Status == data.BookReserved && b.ReservedBy == mID {
			b.Status = data.BookAvailable
			b.ReservedBy = 0
			library.Books[bID] = b
		}
	}(BookId, MemberId)

	return nil
}

func Existence(id int) (bool, error) {
	for bookId := range library.Books {
		if bookId == id {
			return true, nil
		}
	}
	return false, errors.New("we can't get such book")
}

func AddBook(book data.Book) {
	library.Mu.Lock()
	defer library.Mu.Unlock()
	book.ReservedBy = 0
	book.Status = data.BookAvailable
	library.Books[book.Id] = book
}

func RemoveBook(id int) {
	library.Mu.Lock()
	defer library.Mu.Unlock()

	delete(library.Books, id)
}

func BorrowBook(BookId, MemberId int) error {
	library.Mu.Lock()
	defer library.Mu.Unlock()

	book, exists := library.Books[BookId]
	if !exists {
		return errors.New("Book Not Found!")
	}

	member, exists := library.Member[MemberId]
	if !exists {
		return errors.New("Member Does Not Exist!")
	}

	if book.Status == data.BookBorrowed {
		return errors.New("Book already borrowed!")
	}

	if book.Status == data.BookReserved {
		if book.ReservedBy != MemberId {
			return errors.New("Book reserved by another member!")
		}
		book.ReservedBy = 0
	}

	book.Status = data.BookBorrowed
	library.Books[book.Id] = book

	member.BorrowedBooks = append(member.BorrowedBooks, book)
	library.Member[MemberId] = member

	return nil
}

func ReturnBook(BookId, MemberId int) error {
	library.Mu.Lock()
	defer library.Mu.Unlock()

	book, exists := library.Books[BookId]
	if !exists {
		return errors.New("Book not found!")
	}

	member, exists := library.Member[MemberId]
	if !exists {
		return errors.New("Member not found!")
	}

	var updated []data.Book
	found := false
	for _, b := range member.BorrowedBooks {
		if b.Id == BookId {
			found = true
			continue
		}
		updated = append(updated, b)
	}

	if !found {
		return errors.New("This book was not borrowed by the member!")
	}

	book.Status = data.BookAvailable
	library.Books[BookId] = book

	member.BorrowedBooks = updated
	library.Member[MemberId] = member

	return nil
}

func ListAvailableBook() {
	for book := range library.Books {
		if library.Books[book].Status == data.BookAvailable {
			fmt.Println("Book Id: ", book)
			fmt.Println("Book Title: ", library.Books[book].Title)
			fmt.Println("Book Author: ", library.Books[book].Author)
		}
	}
}

func ListBorrowedeBook(memberId int) {
	for _, book := range library.Member[memberId].BorrowedBooks {
		fmt.Println("Book Id: ", book.Id)
		fmt.Println("Book Title is: ", book.Title)
		fmt.Println("Book Author is: ", book.Author)
	}
}

func ReserveBook(BookId, MemberId int) error {

	book, ok := library.Books[BookId]
	if !ok {
		return errors.New("invalid Book Id")
	}

	_, ok = library.Member[MemberId]
	if !ok {
		return errors.New("I cannot find Member with the given id")
	}

	if book.Status != data.BookAvailable {
		return errors.New("Book reserved by another Member")
	}

	reply := make(chan error, 1)
	library.RequestHandler <- data.ReservationRequestType{
		MemberId: MemberId,
		BookId:   BookId,
		Reply:    reply,
	}

	return <-reply
}
