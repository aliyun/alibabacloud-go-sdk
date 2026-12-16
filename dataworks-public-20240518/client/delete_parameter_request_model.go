// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteParameterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteParameterRequest
	GetId() *int64
}

type DeleteParameterRequest struct {
	// The ID of the parameter to delete. You can obtain the ID from the `PagingInfo.Parameters[].Id` field returned by the [ListParameters](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListParameters) operation. Before deletion, you must remove task references to this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s DeleteParameterRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteParameterRequest) GoString() string {
	return s.String()
}

func (s *DeleteParameterRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteParameterRequest) SetId(v int64) *DeleteParameterRequest {
	s.Id = &v
	return s
}

func (s *DeleteParameterRequest) Validate() error {
	return dara.Validate(s)
}
