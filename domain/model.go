package data

import (
	"sync"
	"time"
)

const BookAvailable string = "Available"
const BookBorrowed string = "Borrowed"
const BookReserved string = "Reserved"

type Book struct {
	Id            int
	Title         string
	Author        string
	Status        string
	ReservedBy    int
	ReservedUntil time.Time
}

type ReservationRequestType struct {
	MemberId int
	BookId   int
	Reply    chan error
}

type Library struct {
	Books          map[int]Book
	Member         map[int]Member
	Mu             sync.Mutex
	RequestHandler chan ReservationRequestType
}

type Member struct {
	Id            int
	Name          string
	BorrowedBooks []Book
}
