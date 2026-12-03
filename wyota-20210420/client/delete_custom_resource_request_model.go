// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomResourceId(v string) *DeleteCustomResourceRequest
	GetCustomResourceId() *string
	SetMainBizType(v string) *DeleteCustomResourceRequest
	GetMainBizType() *string
}

type DeleteCustomResourceRequest struct {
	// The ID of the custom resource task to delete.
	//
	// example:
	//
	// cr-***
	CustomResourceId *string `json:"CustomResourceId,omitempty" xml:"CustomResourceId,omitempty"`
	// The business type to which the custom resource belongs.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
}

func (s DeleteCustomResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomResourceRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomResourceRequest) GetCustomResourceId() *string {
	return s.CustomResourceId
}

func (s *DeleteCustomResourceRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *DeleteCustomResourceRequest) SetCustomResourceId(v string) *DeleteCustomResourceRequest {
	s.CustomResourceId = &v
	return s
}

func (s *DeleteCustomResourceRequest) SetMainBizType(v string) *DeleteCustomResourceRequest {
	s.MainBizType = &v
	return s
}

func (s *DeleteCustomResourceRequest) Validate() error {
	return dara.Validate(s)
}
