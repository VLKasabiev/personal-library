package service

import (
    "context"
    myErrors "personal-library/internal/errors"
)

func GetUserIDFromContext(ctx context.Context) (int, error) {
    userID, ok := ctx.Value("userID").(int)
    if !ok {
        return 0, myErrors.ErrUnauthorized
    }
    return userID, nil
}