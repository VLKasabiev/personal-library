package service

import (
	"context"
	"personal-library/internal/dto"
	myErrors "personal-library/internal/errors"
	"personal-library/internal/models"
	"personal-library/internal/repository"
	"personal-library/internal/external"
	"time"
	"fmt"
)

type BookService struct {
	repo *repository.BookRepo
	openLibrary *external.OpenLibraryClient
}

func NewBookService(repo *repository.BookRepo) *BookService {
	return &BookService{repo: repo, openLibrary: external.NewOpenLibraryClient()}
}

func (s *BookService) CreateBookByISBN(ctx context.Context, req *dto.CreateBookByISBNRequest) (*models.Book, error) {
    bookData, err := s.openLibrary.GetBookByISBN(ctx, req.ISBN)
    if err != nil {
        return nil, err
    }
    
    createReq := &dto.CreateBookRequest{
        Title:  bookData.Title,
        Author: bookData.Author,
        Year:   bookData.Year,
        ISBN:   bookData.ISBN,
        Status: models.StatusWant,
        Rating: 1,
        Note:   "",
    }
    
    return s.CreateBook(ctx, createReq)
}

func (s *BookService) CreateBook(ctx context.Context, createReq *dto.CreateBookRequest) (*models.Book, error) {
	currentUserID, err := GetUserIDFromContext(ctx)
    if err != nil {
        return nil, err
    }

	book := &models.Book{
        UserID:    currentUserID,
        Title:     createReq.Title,
        Author:    createReq.Author,
        Year:      createReq.Year,
        ISBN:      createReq.ISBN,
        Status:    createReq.Status,
        Rating:    createReq.Rating,
        Note:      createReq.Note,
    }
	

	return s.repo.Create(ctx, book)
}

func (s *BookService) RestoreBook(ctx context.Context, req *dto.RestoreRequest) (*models.Book, error) {
    currentUserID, err := GetUserIDFromContext(ctx)
    if err != nil {
        return nil, fmt.Errorf("unauthorized: %w", err)
    }
    
    book, err := s.repo.GetByIDIncludeDeleted(ctx, req.ID)
    if err != nil {
        return nil, myErrors.ErrBookNotFound
    }
    
    if book.UserID != currentUserID {
        return nil, myErrors.ErrNotBookAuthor
    }
    
    if book.DeletedAt == nil {
        return nil, fmt.Errorf("book is not deleted")
    }
    
    err = s.repo.Restore(ctx, req.ID)
    if err != nil {
        return nil, fmt.Errorf("failed to restore book: %w", err)
    }
    
    restoredBook, err := s.repo.GetByID(ctx, req.ID)
    if err != nil {
        return nil, fmt.Errorf("book restored but failed to fetch: %w", err)
    }
    
    return restoredBook, nil
}

func (s *BookService) GetStatusesCount(ctx context.Context) (*dto.StatusesCountResponse, error) {
    currentUserID, err := GetUserIDFromContext(ctx)
    if err != nil {
        return nil, fmt.Errorf("unauthorized: %w", err)
    }
    
    counts, err := s.repo.GetStatusesCountByUser(ctx, currentUserID)
    if err != nil {
        return nil, fmt.Errorf("failed to get statuses count: %w", err)
    }
    
    return counts, nil

}

func (s *BookService) GetBookByID(ctx context.Context, id int) (*models.Book, error) {
	book, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, myErrors.ErrBookNotFound
	}

	err = s.ValidateUser(ctx, book.UserID)
	if err != nil {
		return nil, err
	}

	
	return book, nil
}

// func (s *BookService) GetUserBooks(ctx context.Context, userID int) ([]models.Book, error) {
// 	currentUserID, err := GetUserIDFromContext(ctx)
//     if err != nil {
//         return nil, err
//     }
// 	if currentUserID != userID {
// 		return nil, myErrors.ErrAccessDenied
// 	}
// 	return s.repo.GetByUserID(ctx, userID)
// }

func (s *BookService) UpdateBook(ctx context.Context, id int, updateReq *dto.UpdateBookRequest) (*models.Book, error) {
	existingBook, err := s.GetBookByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if updateReq.Title != nil {
		existingBook.Title = *updateReq.Title
	}
	if updateReq.Author != nil {
		existingBook.Author = *updateReq.Author
	}
	if updateReq.Year != nil {
		existingBook.Year = *updateReq.Year
	}
	if updateReq.ISBN != nil {
		existingBook.ISBN = *updateReq.ISBN
	}
	if updateReq.Status != nil {
		existingBook.Status = *updateReq.Status
	}
	if updateReq.Rating != nil {
		existingBook.Rating = *updateReq.Rating
	}
	if updateReq.Note != nil {
		existingBook.Note = *updateReq.Note
	}

	existingBook.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, existingBook); err != nil {
		return nil, err
	}

	return existingBook, nil
}

func (s *BookService) UpdateRating(ctx context.Context, id int, updateRatingReq *dto.UpdateRatingRequest) (*models.Book, error) {
	existingBook, err := s.GetBookByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existingBook.Status != models.StatusDone {
		return nil, myErrors.ErrRatingImpossibleToUpdate
	}
	existingBook.Rating = updateRatingReq.Rating

	if err := s.repo.Update(ctx, existingBook); err != nil {
		return nil, err
	}

	return existingBook, nil
}

func (s *BookService) UpdateStatus(ctx context.Context, id int, updateStatusReq *dto.UpdateStatusRequest) (*models.Book, error) {
	existingBook, err := s.GetBookByID(ctx, id)
	if err != nil {
		return nil, err
	}

	existingBook.Status = models.BookStatus(updateStatusReq.BookStatus)

	if err := s.repo.Update(ctx, existingBook); err != nil {
		return nil, err
	}

	return existingBook, nil
}

func (s *BookService) DeleteBook(ctx context.Context, id int) error {
	currentUserID, err := GetUserIDFromContext(ctx)
    if err != nil {
        return err
    }
	book, err := s.GetBookByID(ctx, id)
	if err != nil {
		return err
	}
	if book.UserID != currentUserID {
		return myErrors.ErrAccessDenied
	}
	return s.repo.Delete(ctx, id)
}

func (s *BookService) GetBooks(ctx context.Context, filter *dto.BookFilter) ([]models.Book, int, error) {
    params := make(map[string]interface{})
    
    if filter.Title != nil {
        params["title"] = "%" + *filter.Title + "%"
    }
    
    if filter.Author != nil {
        params["author"] = "%" + *filter.Author + "%"
    }
    
    if filter.ISBN != nil {
        params["isbn"] = *filter.ISBN
    }
    
    if filter.Status != nil {
        validStatuses := map[string]bool{
            "WANT": true, "READING": true, "DONE": true,
        }
        if !validStatuses[*filter.Status] {
            return nil, 0, fmt.Errorf("недопустимый статус: %s", *filter.Status)
        }
        params["status"] = *filter.Status
    }
    
    if filter.Rating != nil {
        if *filter.Rating < 1 || *filter.Rating > 5 {
            return nil, 0, fmt.Errorf("рейтинг должен быть от 1 до 5")
        }
        params["rating"] = *filter.Rating
    }
    
    if filter.YearFrom != nil {
        params["year_from"] = *filter.YearFrom
    }
    if filter.YearTo != nil {
        params["year_to"] = *filter.YearTo
    }
    
    if filter.RatingFrom != nil {
        params["rating_from"] = *filter.RatingFrom
    }
    if filter.RatingTo != nil {
        params["rating_to"] = *filter.RatingTo
    }
    
    offset := (filter.Page - 1) * filter.PageSize
    params["limit"] = filter.PageSize
    params["offset"] = offset
    
    params["sort_by"] = filter.SortBy
    params["sort_order"] = filter.SortOrder
    
    return s.repo.FindBooks(ctx, params)
}

func (s *BookService) ValidateUser(ctx context.Context, userID int) error {
	currentUserID, err := GetUserIDFromContext(ctx)
    if err != nil {
        return err
    }


	if currentUserID != userID {
		return myErrors.ErrNotBookAuthor
	}
	return nil
}