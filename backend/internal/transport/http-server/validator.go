package http_server

import (
	"reflect"
	"time"

	requestdto "parkly-backend/internal/transport/http-server/dto/request"

	"github.com/go-playground/validator/v10"
)

type customValidator struct {
	v *validator.Validate
}

func newCustomValidator() *customValidator {
	v := validator.New(validator.WithRequiredStructEnabled())

	_ = v.RegisterValidation("timeofday", validateTimeOfDay)

	v.RegisterStructValidation(validateAtLeastOneField,
		requestdto.UpdateParkingDetailsRequest{},
		requestdto.UpdateParkingPricingRequest{},
		requestdto.UpdateParkingRulesRequest{},
		requestdto.UpdateParkingPhotoRequest{},
	)

	return &customValidator{v: v}
}

func (cv *customValidator) Validate(i any) error {
	return cv.v.Struct(i)
}

func validateTimeOfDay(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	switch len(s) {
	case 5:
		_, err := time.Parse("15:04", s)
		return err == nil
	case 8:
		_, err := time.Parse("15:04:05", s)
		return err == nil
	default:
		return false
	}
}

func validateAtLeastOneField(sl validator.StructLevel) {
	val := sl.Current()
	for i := 0; i < val.NumField(); i++ {
		f := val.Field(i)
		if f.Kind() == reflect.Ptr && !f.IsNil() {
			return
		}
	}
	sl.ReportError(val.Interface(), "", "", "atleastonefield", "")
}
