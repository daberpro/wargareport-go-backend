package lib

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

type ValidatorDefinition map[string]map[string]string

func GetValidatorError(bindingErr error, definitions ValidatorDefinition) map[string]string {
	var validationErrors validator.ValidationErrors
	if !errors.As(bindingErr, &validationErrors) {
		return nil
	}

	result := make(map[string]string, len(validationErrors))
	for _, fieldErr := range validationErrors {
		message := "invalid value"
		outputKey := fieldErr.Field()

		if rules, hasRules := definitions[fieldErr.Field()]; hasRules {
			if customMsg, hasMsg := rules[fieldErr.Tag()]; hasMsg {
				message = customMsg
			}
			if alias, hasAlias := rules["alias"]; hasAlias {
				outputKey = alias
			}
		}

		result[outputKey] = message
	}

	return result
}
