package types

// ListResponse - объект для возврата списка данных
type ListResponse[T any] struct {
	List       []T        `json:"list"`
	Pagination Pagination `json:"pagination"`
}

// Pagination - объект подробностей текущей сегментации данных
type Pagination struct {
	CurrentPage uint    `json:"current_page"`
	TotalPages  float64 `json:"total_pages"`
	Size        int     `json:"size"`
}

// StandardResponse - объект ответа выполнения запроса
type StandardResponse[T any] struct {
	Message string `json:"message"`
	Details T      `json:"details"`
}

// ErrorResponse - объект ответа ошибки
type ErrorResponse struct {
	AppErrorCode string `json:"app_error_code"`
	Message      string `json:"message"`
}

func ResponseFromAppError(appError AppError) ErrorResponse {
	return ErrorResponse{
		AppErrorCode: appError.AppErrorCode,
		Message:      appError.Message,
	}
}

// VanityUrlResponse - ответ приходящий api steam при запросе получения steam id
type VanityUrlResponse struct {
	Response struct {
		SteamId string `json:"steamid"`
		Success int    `json:"success"`
		Message string `json:"message"`
	} `json:"response"`
}
