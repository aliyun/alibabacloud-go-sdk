// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteOptimizationProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDeleted(v bool) *DeleteOptimizationProjectResponseBody
	GetDeleted() *bool
	SetRequestId(v string) *DeleteOptimizationProjectResponseBody
	GetRequestId() *string
}

type DeleteOptimizationProjectResponseBody struct {
	// Indicates whether the deletion operation is completed.
	//
	// example:
	//
	// true
	Deleted *bool `json:"deleted,omitempty" xml:"deleted,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-3D4E-5F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteOptimizationProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteOptimizationProjectResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteOptimizationProjectResponseBody) GetDeleted() *bool {
	return s.Deleted
}

func (s *DeleteOptimizationProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteOptimizationProjectResponseBody) SetDeleted(v bool) *DeleteOptimizationProjectResponseBody {
	s.Deleted = &v
	return s
}

func (s *DeleteOptimizationProjectResponseBody) SetRequestId(v string) *DeleteOptimizationProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteOptimizationProjectResponseBody) Validate() error {
	return dara.Validate(s)
}
