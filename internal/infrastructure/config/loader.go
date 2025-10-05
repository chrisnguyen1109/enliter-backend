package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

func Load(configs []any, filenames ...string) error {
	_ = godotenv.Load(filenames...)
	validate := validator.New()

	// set custom field names
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		if env := fld.Tag.Get("env"); env != "" {
			return env
		}

		return fld.Name
	})

	for _, cfg := range configs {
		if err := cleanenv.ReadEnv(cfg); err != nil {
			return fmt.Errorf("error reading environment %T: %w", cfg, err)
		}

		if err := validate.Struct(cfg); err != nil {
			return fmt.Errorf(
				"error validating environment %T: %s",
				cfg,
				formatValidationErrors(err),
			)
		}
	}

	return nil
}

func formatValidationErrors(err error) string {
	details := []string{}

	var valErrs validator.ValidationErrors
	if !errors.As(err, &valErrs) {
		return err.Error()
	}

	for _, e := range valErrs {
		switch e.Tag() {
		case "required":
			details = append(details, fmt.Sprintf("%s is required", e.Field()))
		case "oneof":
			details = append(details, fmt.Sprintf("%s must be one of %s", e.Field(), e.Param()))
		default:
			details = append(details, fmt.Sprintf("%s failed validation: %s", e.Field(), e.Tag()))
		}
	}

	return strings.Join(details, "; ")
}
