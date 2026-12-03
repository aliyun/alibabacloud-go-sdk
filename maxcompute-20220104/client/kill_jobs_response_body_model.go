// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iKillJobsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *KillJobsResponseBody
	GetData() *string
	SetHttpCode(v int32) *KillJobsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *KillJobsResponseBody
	GetRequestId() *string
}

type KillJobsResponseBody struct {
	// Returns success if the operation is successful.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// Indicates whether the operation is successful. If the value is not empty and is not 200, the operation failed.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0abb7ede16814560741256732e91b6
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s KillJobsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s KillJobsResponseBody) GoString() string {
	return s.String()
}

func (s *KillJobsResponseBody) GetData() *string {
	return s.Data
}

func (s *KillJobsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *KillJobsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *KillJobsResponseBody) SetData(v string) *KillJobsResponseBody {
	s.Data = &v
	return s
}

func (s *KillJobsResponseBody) SetHttpCode(v int32) *KillJobsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *KillJobsResponseBody) SetRequestId(v string) *KillJobsResponseBody {
	s.RequestId = &v
	return s
}

func (s *KillJobsResponseBody) Validate() error {
	return dara.Validate(s)
}
