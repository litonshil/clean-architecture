package response

import "net/http"

type Response struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(message string, data interface{}) (int, Response) {
	return http.StatusOK, Response{Message: message, Data: data}
}

func SuccessfullyCreated(message string) (int, Response) {
	return http.StatusCreated, Response{Message: message}
}

func BadRequest(message string) (int, Response) {
	return http.StatusBadRequest, Response{Message: message}
}

func Unauthorized(message string) (int, Response) {
	return http.StatusUnauthorized, Response{Message: message}
}

func InternalServerError(message string) (int, Response) {
	return http.StatusInternalServerError, Response{Message: message}
}

func Forbidden(message string) (int, Response) {
	return http.StatusForbidden, Response{Message: message}
}
