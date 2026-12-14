// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTicketRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v string) *CreateTicketRequest
	GetCategoryId() *string
	SetDescription(v string) *CreateTicketRequest
	GetDescription() *string
	SetSeverity(v int32) *CreateTicketRequest
	GetSeverity() *int32
}

type CreateTicketRequest struct {
	// This parameter is required.
	CategoryId *string `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// This parameter is required.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// This parameter is required.
	Severity *int32 `json:"Severity,omitempty" xml:"Severity,omitempty"`
}

func (s CreateTicketRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTicketRequest) GoString() string {
	return s.String()
}

func (s *CreateTicketRequest) GetCategoryId() *string {
	return s.CategoryId
}

func (s *CreateTicketRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateTicketRequest) GetSeverity() *int32 {
	return s.Severity
}

func (s *CreateTicketRequest) SetCategoryId(v string) *CreateTicketRequest {
	s.CategoryId = &v
	return s
}

func (s *CreateTicketRequest) SetDescription(v string) *CreateTicketRequest {
	s.Description = &v
	return s
}

func (s *CreateTicketRequest) SetSeverity(v int32) *CreateTicketRequest {
	s.Severity = &v
	return s
}

func (s *CreateTicketRequest) Validate() error {
	return dara.Validate(s)
}
