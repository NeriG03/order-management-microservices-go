package pkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ApiError representa un error de validación formateado para la API
type ApiError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrorResponse es la estructura de respuesta para errores de validación
type ValidationErrorResponse struct {
	Status  string     `json:"status"`
	Message string     `json:"message"`
	Errors  []ApiError `json:"errors"`
}

// GetErrorMsg traduce los errores de validación de validator a mensajes legibles
// Esto actúa como un "Exception Filter" similar a NestJS
func GetErrorMsg(fe validator.FieldError) string {
	// fe.Tag() retorna el nombre de la validación que falló
	switch fe.Tag() {
	case "required":
		return "Este campo es obligatorio"
	case "email":
		return "Debe ser un correo electrónico válido"
	case "gte":
		return "Debe ser mayor o igual a " + fe.Param()
	case "gt":
		return "Debe ser mayor que " + fe.Param()
	case "lte":
		return "Debe ser menor o igual a " + fe.Param()
	case "lt":
		return "Debe ser menor que " + fe.Param()
	case "min":
		return "Debe tener al menos " + fe.Param() + " caracteres"
	case "max":
		return "Debe tener como máximo " + fe.Param() + " caracteres"
	case "len":
		return "Debe tener exactamente " + fe.Param() + " caracteres"
	case "eq":
		return "Debe ser igual a " + fe.Param()
	case "ne":
		return "No debe ser igual a " + fe.Param()
	case "oneof":
		return "Debe ser uno de: " + fe.Param()
	case "url":
		return "Debe ser una URL válida"
	case "uri":
		return "Debe ser una URI válida"
	case "uuid":
		return "Debe ser un UUID válido"
	case "alpha":
		return "Solo debe contener letras"
	case "alphanum":
		return "Solo debe contener letras y números"
	case "numeric":
		return "Solo debe contener números"
	case "number":
		return "Debe ser un número válido"
	case "hexadecimal":
		return "Debe ser un valor hexadecimal válido"
	case "lowercase":
		return "Debe estar en minúsculas"
	case "uppercase":
		return "Debe estar en mayúsculas"
	case "contains":
		return "Debe contener '" + fe.Param() + "'"
	case "containsany":
		return "Debe contener al menos uno de: " + fe.Param()
	case "excludes":
		return "No debe contener '" + fe.Param() + "'"
	case "startswith":
		return "Debe comenzar con '" + fe.Param() + "'"
	case "endswith":
		return "Debe terminar con '" + fe.Param() + "'"
	case "datetime":
		return "Debe ser una fecha válida con formato: " + fe.Param()
	case "json":
		return "Debe ser un JSON válido"
	case "jwt":
		return "Debe ser un JWT válido"
	case "e164":
		return "Debe ser un número de teléfono válido (formato E.164)"
	case "isbn":
		return "Debe ser un ISBN válido"
	case "isbn10":
		return "Debe ser un ISBN-10 válido"
	case "isbn13":
		return "Debe ser un ISBN-13 válido"
	case "creditcard":
		return "Debe ser un número de tarjeta de crédito válido"
	case "ip":
		return "Debe ser una dirección IP válida"
	case "ipv4":
		return "Debe ser una dirección IPv4 válida"
	case "ipv6":
		return "Debe ser una dirección IPv6 válida"
	case "cidr":
		return "Debe ser una notación CIDR válida"
	case "mac":
		return "Debe ser una dirección MAC válida"
	case "latitude":
		return "Debe ser una latitud válida"
	case "longitude":
		return "Debe ser una longitud válida"
	case "eqfield":
		return "Debe ser igual al campo " + fe.Param()
	case "nefield":
		return "No debe ser igual al campo " + fe.Param()
	case "gtfield":
		return "Debe ser mayor que el campo " + fe.Param()
	case "gtefield":
		return "Debe ser mayor o igual al campo " + fe.Param()
	case "ltfield":
		return "Debe ser menor que el campo " + fe.Param()
	case "ltefield":
		return "Debe ser menor o igual al campo " + fe.Param()
	case "file":
		return "Debe ser un archivo válido"
	case "image":
		return "Debe ser una imagen válida"
	case "base64":
		return "Debe ser un valor base64 válido"
	case "html":
		return "Debe ser HTML válido"
	case "html_encoded":
		return "Debe estar codificado en HTML"
	case "unique":
		return "Los valores deben ser únicos"
	case "boolean":
		return "Debe ser un valor booleano"
	default:
		return fmt.Sprintf("Error de validación en el campo (regla: %s)", fe.Tag())
	}
}

// FormatFieldName convierte el nombre del campo de formato struct a formato JSON
// Ejemplo: "UserName" -> "user_name" o usa el tag json si existe
func FormatFieldName(field string) string {
	// Convertimos PascalCase a snake_case para consistencia con JSON
	return strings.ToLower(field)
}

// ParseValidationErrors convierte los errores de validator a una lista de ApiError
func ParseValidationErrors(err error) []ApiError {
	var apiErrors []ApiError

	// Type assertion para verificar si es un error de validación
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range validationErrors {
			apiErrors = append(apiErrors, ApiError{
				Field:   FormatFieldName(fe.Field()),
				Message: GetErrorMsg(fe),
			})
		}
		return apiErrors
	}

	// Manejar errores de tipo JSON (json.UnmarshalTypeError)
	var unmarshalTypeError *json.UnmarshalTypeError
	if errors.As(err, &unmarshalTypeError) {
		apiErrors = append(apiErrors, ApiError{
			Field:   strings.ToLower(unmarshalTypeError.Field),
			Message: fmt.Sprintf("Debe ser de tipo %s", getSpanishType(unmarshalTypeError.Type.String())),
		})
		return apiErrors
	}

	// Manejar errores de JSON malformado (json.SyntaxError)
	var syntaxError *json.SyntaxError
	if errors.As(err, &syntaxError) {
		apiErrors = append(apiErrors, ApiError{
			Field:   "body",
			Message: "JSON malformado, verifica la sintaxis",
		})
		return apiErrors
	}

	// Si no es ningún error conocido, crear un error genérico
	if err != nil {
		apiErrors = append(apiErrors, ApiError{
			Field:   "body",
			Message: err.Error(),
		})
	}

	return apiErrors
}

// getSpanishType convierte tipos de Go a nombres legibles en español
func getSpanishType(goType string) string {
	switch goType {
	case "int", "int8", "int16", "int32", "int64":
		return "número entero"
	case "uint", "uint8", "uint16", "uint32", "uint64":
		return "número entero positivo"
	case "float32", "float64":
		return "número decimal"
	case "string":
		return "texto"
	case "bool":
		return "booleano (true/false)"
	default:
		return goType
	}
}

// NewValidationErrorResponse crea una respuesta de error de validación formateada
func NewValidationErrorResponse(err error) ValidationErrorResponse {
	return ValidationErrorResponse{
		Status:  "error",
		Message: "Error de validación en los datos enviados",
		Errors:  ParseValidationErrors(err),
	}
}
