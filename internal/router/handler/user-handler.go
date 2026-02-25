package http

import (
	"net/http"
	"personal-library/internal/models"
	"strconv"
	"personal-library/internal/dto"
	"github.com/labstack/echo/v4"
)



func (h *Handler) initPublicUserRoutes(api *echo.Group) {
	api.POST("/login", h.Login)
	api.POST("/users", h.RegisterUser)
}

func (h *Handler) initPrivateUserRoutes(api *echo.Group) {
	users := api.Group("/users")

	users.GET("/:id", h.GetUserByID)
	users.PATCH("/:id", h.UpdateUser)
	users.DELETE("/:id", h.DeleteUser)
}


func (h *Handler) Login(c echo.Context) error {
	var req dto.LoginRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "неверный формат данных",
		})
	}

	token, err := h.userService.Login(
		c.Request().Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   map[string]string{"token": token},
	})
}

func (h *Handler) RegisterUser(c echo.Context) error {
	var req dto.RegisterRequest
    
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "неверный формат данных",
        })
    }

    user := models.User{
        Name:     req.Name,
        Email:    req.Email,
        Password: req.Password,
    }

	if err := h.userService.Register(c.Request().Context(), &user); err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return c.JSON(http.StatusCreated, Response{
		Status: "success",
		Data:   user,
	})
}


func (h *Handler) GetUserByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "некорректный ID",
		})
	}

	user, err := h.userService.GetUserByID(c.Request().Context(), id)
	if err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   user,
	})
}

func (h *Handler) UpdateUser(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "некорректный ID",
		})
	}

	var req dto.UpdateUserRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "неверный JSON",
        })
    }

    updatedUser, err := h.userService.UpdateProfile(c.Request().Context(), id, req)
    if err != nil {
		return h.errorHandler.HandleError(c, err)
	}			

	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   updatedUser,
	})
}

func (h *Handler) DeleteUser(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "некорректный ID",
		})
	}

	if err := h.userService.DeleteAccount(c.Request().Context(), id); err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   map[string]string{"message": "пользователь успешно удален"},
	})
}