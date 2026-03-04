package http

import (
	"net/http"
	"personal-library/internal/models"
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

// Login аутентифицирует пользователя и возвращает JWT токен
// @Summary Вход в систему
// @Description Аутентификация пользователя по email и паролю, получение JWT токена
// @Tags Users
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Данные для входа"
// @Success 200 {object} Response{data=object{token=string}} "JWT токен"
// @Failure 400 {object} Response "Неверные данные запроса"
// @Failure 401 {object} Response "Неверный email или пароль"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /login [post]
func (h *Handler) Login(c echo.Context) error {
	h.logger.Info("Login attempt")
	var req dto.LoginRequest

	if err := h.bindAndValidate(c, &req); err != nil {
        return err
    }

	h.logger.Infof("Login attempt for email: %s", req.Email)

	token, err := h.userService.Login(
		c.Request().Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		h.logger.Warnf("Failed login attempt for email %s: %v", req.Email, err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successful login for email: %s", req.Email)

	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   map[string]string{"token": token},
	})
}

// RegisterUser регистрирует нового пользователя
// @Summary Регистрация пользователя
// @Description Создает нового пользователя с указанными данными
// @Tags Users
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Данные для регистрации"
// @Success 201 {object} Response{data=models.User} "Созданный пользователь"
// @Failure 400 {object} Response "Неверные данные запроса"
// @Failure 409 {object} Response "Пользователь с таким email уже существует"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /users [post]
func (h *Handler) RegisterUser(c echo.Context) error {
	h.logger.Info("New user registration attempt")
	var req dto.RegisterRequest

	if err := h.bindAndValidate(c, &req); err != nil {
        return err
    }


	h.logger.Infof("Registration attempt for email: %s, name: %s", req.Email, req.Name)

    user := models.User{
        Name:     req.Name,
        Email:    req.Email,
        Password: req.Password,
    }

	if err := h.userService.Register(c.Request().Context(), &user); err != nil {
		h.logger.Errorf("Failed registration for email %s: %v", req.Email, err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successfully registered user with email: %s, ID: %d", req.Email, user.ID)

	return c.JSON(http.StatusCreated, Response{
		Status: "success",
		Data:   user,
	})
}

// GetUserByID возвращает информацию о пользователе
// @Summary Получить пользователя по ID
// @Description Возвращает информацию о пользователе (только для своего профиля)
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID пользователя" minimum(1)
// @Success 200 {object} Response{data=models.User} "Информация о пользователе"
// @Failure 400 {object} Response "Неверный ID"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (можно только свой профиль)"
// @Failure 404 {object} Response "Пользователь не найден"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /users/{id} [get]
func (h *Handler) GetUserByID(c echo.Context) error {
	id, err := h.parseID(c)
    if err != nil {
        return err
    }

	h.logger.Infof("Fetching user by ID: %d", id)

	user, err := h.userService.GetUserByID(c.Request().Context(), id)
	if err != nil {
		 h.logger.Errorf("Failed to fetch user %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
	}


	h.logger.Infof("Successfully fetched user: %d", id)
	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   user,
	})
}


// UpdateUser обновляет данные пользователя
// @Summary Обновить пользователя
// @Description Обновляет информацию о пользователе (только для своего профиля)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID пользователя" minimum(1)
// @Param request body dto.UpdateUserRequest true "Данные для обновления"
// @Success 200 {object} Response{data=models.User} "Обновленный пользователь"
// @Failure 400 {object} Response "Неверные данные запроса"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (можно только свой профиль)"
// @Failure 404 {object} Response "Пользователь не найден"
// @Failure 409 {object} Response "Email уже используется"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /users/{id} [patch]
func (h *Handler) UpdateUser(c echo.Context) error {
	id, err := h.parseID(c)
    if err != nil {
        return err
    }

	var req dto.UpdateUserRequest
	if err := h.bindAndValidate(c, &req); err != nil {
        return err
    }

	h.logger.Infof("Updating user %d.", 
        id, 
    )

    updatedUser, err := h.userService.UpdateProfile(c.Request().Context(), id, req)
    if err != nil {
		h.logger.Errorf("Failed to update user %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
	}			

	h.logger.Infof("Successfully updated user: %d", id)
	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   updatedUser,
	})
}


// DeleteUser мягко удаляет пользователя
// @Summary Удалить пользователя
// @Description Мягкое удаление пользователя (только для своего профиля)
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID пользователя" minimum(1)
// @Success 200 {object} Response{data=object{message=string}} "Сообщение об успешном удалении"
// @Failure 400 {object} Response "Неверный ID"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (можно только свой профиль)"
// @Failure 404 {object} Response "Пользователь не найден"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /users/{id} [delete]
func (h *Handler) DeleteUser(c echo.Context) error {
	id, err := h.parseID(c)
    if err != nil {
        return err
    }
	h.logger.Infof("Soft deleting user: %d", id)

	if err := h.userService.DeleteAccount(c.Request().Context(), id); err != nil {
		h.logger.Errorf("Failed to delete user %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successfully soft deleted user: %d", id)
	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   map[string]string{"message": "пользователь успешно удален"},
	})
}