// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTid(v int64) *DeleteUserRequest
	GetTid() *int64
	SetUid(v string) *DeleteUserRequest
	GetUid() *string
}

type DeleteUserRequest struct {
	// The tenant ID.
	//
	// > You can obtain the tenant ID by moving the pointer over the profile picture in the upper-right corner of the DMS console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 23****
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// The UID of the Alibaba Cloud account.
	//
	// This parameter is required.
	//
	// example:
	//
	// 16488219****
	Uid *string `json:"Uid,omitempty" xml:"Uid,omitempty"`
}

func (s DeleteUserRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserRequest) GoString() string {
	return s.String()
}

func (s *DeleteUserRequest) GetTid() *int64 {
	return s.Tid
}

func (s *DeleteUserRequest) GetUid() *string {
	return s.Uid
}

func (s *DeleteUserRequest) SetTid(v int64) *DeleteUserRequest {
	s.Tid = &v
	return s
}

func (s *DeleteUserRequest) SetUid(v string) *DeleteUserRequest {
	s.Uid = &v
	return s
}

func (s *DeleteUserRequest) Validate() error {
	return dara.Validate(s)
}
