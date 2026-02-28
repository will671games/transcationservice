package validator

import (
	playground "github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type CustomEchoValidator struct {
	Validator *playground.Validate
}

func (cv *CustomEchoValidator) Validate(i interface{}) error {
	// Валидируем структуру с помощью go-playground/validator
	// Struct проверяет все теги validate в структуре (required, min, max и т.д.)
	if err := cv.Validator.Struct(i); err != nil {
		// Если валидация не прошла, возвращаем HTTP 400 Bad Request
		// SetInternal сохраняет исходную ошибку для логирования
		return echo.ErrBadRequest.SetInternal(err)
	}
	// Если валидация прошла успешно, возвращаем nil
	return nil
}

func New() *playground.Validate {
	// Создаем и возвращаем новый экземпляр валидатора
	// playground.New() создает валидатор из библиотеки go-playground/validator
	// Валидатор используется для проверки данных на основе тегов validate в структурах
	return playground.New()
}

/*
Обоснование реализации:

1. Адаптер для интеграции go-playground/validator с Echo:
   - Echo требует интерфейс Validator с методом Validate()
   - CustomEchoValidator оборачивает go-playground/validator
   - Единая точка валидации для всех handlers
   - Использование стандартной библиотеки валидации Go

2. Возврат HTTP ошибок вместо обычных ошибок:
   - SetInternal сохраняет исходную ошибку для логирования
   - ErrBadRequest возвращает правильный HTTP статус код
   - Упрощает обработку ошибок в handlers
   - Соответствует best practices Echo

3. Использование go-playground/validator:
   - Популярная и надежная библиотека валидации
   - Поддержка множества правил валидации через теги
   - Хорошая производительность
   - Активное сообщество и поддержка
*/
