package middleware

import (
	v1 "github.com/velonyapp/ai/gen/api/v1"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"go.einride.tech/aip/fieldbehavior"
	"google.golang.org/protobuf/proto"
)

type Validation middleware.Middleware

func NewValidation() Validation {
	return Validation(
		validate.Validator(func(req any) error {
			switch r := req.(type) {
			case *v1.UpdateModelRequest:
				if r.Model == nil {
					return fieldbehavior.ValidateRequiredFields(r)
				}
				return fieldbehavior.ValidateRequiredFieldsWithMask(r.Model, r.UpdateMask)

			case *v1.UpdateAgentRequest:
				if r.Agent == nil {
					return fieldbehavior.ValidateRequiredFields(r)
				}
				return fieldbehavior.ValidateRequiredFieldsWithMask(r.Agent, r.UpdateMask)

			case proto.Message:
				return fieldbehavior.ValidateRequiredFields(r)

			default:
				return nil
			}
		}),
	)
}

func (m Validation) Middleware() middleware.Middleware {
	return middleware.Middleware(m)
}
