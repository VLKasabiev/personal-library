package errors

import (
    "errors"
    "github.com/go-playground/validator/v10"
)    

var (
    // 400
    ErrRatingImpossibleToUpdate = errors.New("To set the rating status must be 'DONE'")
    ErrInvalidPassword          = errors.New("invalid password")
    
    // 404
    ErrBookNotFound             = errors.New("book not found")
    ErrUserNotFoundByEmail      = errors.New("user with this email not found")
    ErrUserNotFound             = errors.New("user not found")
    
    // 403 //TODO Надо поменять текст ErrNotBookAuthor
    ErrNotBookAuthor            = errors.New("access denied, you are not the author of this book")
    ErrAccessDenied             = errors.New("access denied: cannot access another user's data")
    
    // 401
    ErrUnauthorized             = errors.New("user not authenticated")

    //409
    ErrBookIsNotDeleted         = errors.New("book cannot be restored because it's not deleted")
    ErrEmailAlreadyExists       = errors.New("user with this email already exists")
)


func GetHTTPStatus(err error) int {
    if _, ok := err.(validator.ValidationErrors); ok {
        return 400
    }
    switch {
    case errors.Is(err, ErrRatingImpossibleToUpdate):
        return 400
    case errors.Is(err, ErrInvalidPassword):
        return 400
    case errors.Is(err, ErrBookNotFound):
        return 404
    case errors.Is(err, ErrUserNotFoundByEmail):
        return 404
    case errors.Is(err, ErrUserNotFound):
        return 404
    case errors.Is(err, ErrNotBookAuthor):
        return 403
    case errors.Is(err, ErrAccessDenied):
        return 403
    case errors.Is(err, ErrUnauthorized):
        return 401
    case errors.Is(err, ErrBookIsNotDeleted):
        return 409
    case errors.Is(err, ErrEmailAlreadyExists):
        return 409
    default:
        return 500
    }
}