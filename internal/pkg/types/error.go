package types

import (
	"fmt"
	"net/http"
)

// AppError - объект ошибки для внутренней работы
type AppError struct {
	AppErrorCode string //Внутренний код ошибки
	Message      string //Сообщение для вывода пользователю, не писать техническую информацию, не писать err.Error, простой текст "Объект не найден", "Имя занято" и т.д.
	Debug        string //Сообщение для логов, писать более подробно о случившимся, не писать err.Error, пример "Ошибка проверки уникальности объекта при обновлении записи"
	StatusCode   int    //http status возврата ответа
	Err          error  //Объект ошибки, помещать сюда просто err, больше ничего
}

// Error - составить строку ошибки
func (e *AppError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("[%s] %s. %s: %v", e.AppErrorCode, e.Message, e.Debug, e.Err)
	}
	return e.Err.Error()
}

// Unwrap - получить только ошибку
func (e *AppError) Unwrap() error {
	return e.Err
}

// Готовые объекты ошибки
var (
	// ErrBadRequest - ошибка из-за данных внутри запроса
	ErrBadRequest = AppError{
		AppErrorCode: "BAD REQUEST",
		Message:      "Неверный запрос",
		StatusCode:   http.StatusBadRequest,
		Err:          nil,
	}
	// ErrNotFound - ошибка не найденных данных
	ErrNotFound = AppError{
		AppErrorCode: "NOT FOUND",
		Message:      "Данные не найдены",
		StatusCode:   http.StatusNotFound,
		Err:          nil,
	}
	// ErrUnauthorized - ошибка получения данных для которых требуется авторизация
	ErrUnauthorized = AppError{
		AppErrorCode: "UNAUTHORIZED",
		Message:      "Не авторизирован",
		StatusCode:   http.StatusUnauthorized,
		Err:          nil,
	}
	// ErrForbidden - ошибка получения данных для которых требуется доступ
	ErrForbidden = AppError{
		AppErrorCode: "FORBIDDEN",
		Message:      "Доступ запрещен",
		StatusCode:   http.StatusForbidden,
		Err:          nil,
	}
	// ErrInternal - ошибка на стороне сервера
	ErrInternal = AppError{
		AppErrorCode: "INTERNAL SERVER ERROR",
		Message:      "Ошибка обработки на сервере",
		StatusCode:   http.StatusInternalServerError,
		Err:          nil,
	}
	// ErrConflict - ошибка из-за конфликта данных, повторные записи например
	ErrConflict = AppError{
		AppErrorCode: "CONFLICT",
		Message:      "Конфликт данных",
		StatusCode:   http.StatusConflict,
		Err:          nil,
	}
)

// ExtendAppError - изменить часть полей объект ошибки на иные
func ExtendAppError(message, debug string, err error, current AppError) *AppError {
	if message != "" {
		current.Message = message
	}
	if debug != "" {
		current.Debug = debug
	}
	if err != nil {
		current.Err = err
	}
	return &current
}
