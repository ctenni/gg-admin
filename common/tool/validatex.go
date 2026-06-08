package tool

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

func ValidatorT[T any](t T) (err error) {
	err = validate.Struct(t)
	var validateErrs validator.ValidationErrors
	if errors.As(err, &validateErrs) && len(validateErrs) > 0 {
		//for _, e := range validateErrs {
		//	fmt.Println(e.Namespace())
		//	fmt.Println(e.Field())
		//	fmt.Println(e.StructNamespace())
		//	fmt.Println(e.StructField())
		//	fmt.Println(e.Tag())
		//	fmt.Println(e.ActualTag())
		//	fmt.Println(e.Kind())
		//	fmt.Println(e.Type())
		//	fmt.Println(e.Value())
		//	fmt.Println(e.Param())
		//	fmt.Println()
		//}
		err = errors.New("[param err] " + validateErrs[0].Field() + ":" + validateErrs[0].Tag())
		return
	}
	var invalidValidationError *validator.InvalidValidationError
	if errors.As(err, &invalidValidationError) {
		err = errors.New("invalid validation")
		return
	}
	return
}
