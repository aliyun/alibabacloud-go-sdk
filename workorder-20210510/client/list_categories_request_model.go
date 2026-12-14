// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCategoriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetParentId(v int64) *ListCategoriesRequest
	GetParentId() *int64
}

type ListCategoriesRequest struct {
	// This parameter is required.
	ParentId *int64 `json:"ParentId,omitempty" xml:"ParentId,omitempty"`
}

func (s ListCategoriesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCategoriesRequest) GoString() string {
	return s.String()
}

func (s *ListCategoriesRequest) GetParentId() *int64 {
	return s.ParentId
}

func (s *ListCategoriesRequest) SetParentId(v int64) *ListCategoriesRequest {
	s.ParentId = &v
	return s
}

func (s *ListCategoriesRequest) Validate() error {
	return dara.Validate(s)
}
