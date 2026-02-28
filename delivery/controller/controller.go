package controller

import (
	"bufio"
	"fmt"
	data "library/domain"
	"library/usecase"
	"os"
	"strconv"
	"strings"
	"time"
)

func Controller() {
	fmt.Println("1. Add book")
	fmt.Println("2. Remove Book")
	fmt.Println("3. BorrowBook")
	fmt.Println("4. Return Book")
	fmt.Println("5. List Available Book")
	fmt.Println("6. List Borrowed Book")
	fmt.Println("7. Reserve Book")
	fmt.Println("8. Exit")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("Enter Your Choice: ")
		inputStr, err := reader.ReadString('\n')
		id, err := strconv.Atoi(strings.TrimSpace(inputStr))
		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			fmt.Println()
			continue
		}

		switch id {
		case 1:
			fmt.Print("Enter Book Id: ")
			idStr, err := reader.ReadString('\n')
			id, err := strconv.Atoi(strings.TrimSpace(idStr))
			if err != nil {
				fmt.Println("Enter Valid Id")
				fmt.Println()
				continue
			}

			fmt.Print("Enter Book Title: ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)

			fmt.Print("Enter Book Author: ")
			author, _ := reader.ReadString('\n')
			author = strings.TrimSpace(author)

			usecase.AddBook(data.Book{
				Id:     id,
				Title:  title,
				Author: author,
			})

			fmt.Printf("Book Added: %s by %s\n", title, author)
			fmt.Println()
		case 2:
			fmt.Print("Enter Book Id: ")
			idStr, err := reader.ReadString('\n')
			id, err := strconv.Atoi(strings.TrimSpace(idStr))
			if err != nil {
				fmt.Println("Enter Valid Id")
				fmt.Println()
				continue
			}

			err = usecase.RemoveBook(id)
			if err != nil {
				fmt.Println(err)
				fmt.Println()
				continue
			}

			fmt.Printf("Book removed \n")
			fmt.Println()
		case 3:
			fmt.Print("Enter Book Id: ")
			idStr, err := reader.ReadString('\n')
			id, err := strconv.Atoi(strings.TrimSpace(idStr))
			if err != nil {
				fmt.Println("Enter Valid Book Id")
				fmt.Println()
				continue
			}

			fmt.Print("Enter Member Id: ")
			MemberIdStr, err := reader.ReadString('\n')
			MemberId, err := strconv.Atoi(strings.TrimSpace(MemberIdStr))
			if err != nil {
				fmt.Println("Enter Valid Member Id")
				fmt.Println()
				continue
			}

			err = usecase.BorrowBook(id, MemberId)
			if err != nil {
				fmt.Println(err)
				fmt.Println()
				continue
			}

			fmt.Printf("Book Borrowed \n")
			fmt.Println()
		case 4:
			fmt.Print("Enter Book Id: ")
			idStr, err := reader.ReadString('\n')
			id, err := strconv.Atoi(strings.TrimSpace(idStr))
			if err != nil {
				fmt.Println("Enter Valid Book Id")
				fmt.Println()
				continue
			}

			fmt.Print("Enter Member Id: ")
			MemberIdStr, err := reader.ReadString('\n')
			MemberId, err := strconv.Atoi(strings.TrimSpace(MemberIdStr))
			if err != nil {
				fmt.Println("Enter Valid Member Id")
				fmt.Println()
				continue
			}

			err = usecase.ReturnBook(id, MemberId)
			if err != nil {
				fmt.Println(err)
				fmt.Println()
				continue
			}

			fmt.Printf("Book Returned \n")
			fmt.Println()

		case 5:
			usecase.ListAvailableBook()
		case 6:
			fmt.Print("Enter Member Id: ")
			MemberIdStr, err := reader.ReadString('\n')
			MemberId, err := strconv.Atoi(strings.TrimSpace(MemberIdStr))
			if err != nil {
				fmt.Println("Enter Valid Member Id")
				fmt.Println()
				continue
			}
			usecase.ListBorrowedeBook(MemberId)
		case 7:
			fmt.Print("Enter BookId: ")
			idStr, err := reader.ReadString('\n')
			id, err := strconv.Atoi(strings.TrimSpace(idStr))
			if err != nil {
				fmt.Println("You Enter invalid Bookid")
				continue
			}

			fmt.Print("Enter Member Id: ")
			MemberIdStr, err := reader.ReadString('\n')
			MemberId, err := strconv.Atoi(strings.TrimSpace(MemberIdStr))
			if err != nil {
				fmt.Println("You Enter invalid Member Id")
				fmt.Println()
				continue
			}

			err = usecase.ReserveBook(id, MemberId)
			if err != nil {
				fmt.Println(err)
				fmt.Println()
			} else {
				fmt.Println("Book Reserved Succesfully for 5 Second")
				fmt.Println()
			}
		case 8:
			fmt.Println("Exiting...")
			time.Sleep(1 * time.Second)
			fmt.Println("Good Bye")
			fmt.Println()
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}
