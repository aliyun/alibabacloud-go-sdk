// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSchemaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *CreateSchemaRequest
	GetComment() *string
}

type CreateSchemaRequest struct {
	// The comment for the schema.
	//
	// example:
	//
	// Used to organize sample data
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
}

func (s CreateSchemaRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSchemaRequest) GoString() string {
	return s.String()
}

func (s *CreateSchemaRequest) GetComment() *string {
	return s.Comment
}

func (s *CreateSchemaRequest) SetComment(v string) *CreateSchemaRequest {
	s.Comment = &v
	return s
}

func (s *CreateSchemaRequest) Validate() error {
	return dara.Validate(s)
}
