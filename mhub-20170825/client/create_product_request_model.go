// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProductRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateProductRequest
	GetDescription() *string
	SetName(v string) *CreateProductRequest
	GetName() *string
}

type CreateProductRequest struct {
	// Briefly describes the purpose of the project.
	//
	// example:
	//
	// AAA
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Sets the name of the project. The name must be 1 to 30 characters in length and can contain Chinese characters, uppercase and lowercase English letters, digits, and underscores (_).
	//
	// This parameter is required.
	//
	// example:
	//
	// My project name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateProductRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProductRequest) GoString() string {
	return s.String()
}

func (s *CreateProductRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateProductRequest) GetName() *string {
	return s.Name
}

func (s *CreateProductRequest) SetDescription(v string) *CreateProductRequest {
	s.Description = &v
	return s
}

func (s *CreateProductRequest) SetName(v string) *CreateProductRequest {
	s.Name = &v
	return s
}

func (s *CreateProductRequest) Validate() error {
	return dara.Validate(s)
}
