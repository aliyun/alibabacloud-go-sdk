// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataSourceTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateDataSourceTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateDataSourceTableResponseBody
	GetSuccess() *bool
}

type CreateDataSourceTableResponseBody struct {
	// The ID of the request. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 0000-ABCD-EFG****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values:
	//
	// - true: The call was successful.
	//
	// - false: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateDataSourceTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDataSourceTableResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDataSourceTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDataSourceTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateDataSourceTableResponseBody) SetRequestId(v string) *CreateDataSourceTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDataSourceTableResponseBody) SetSuccess(v bool) *CreateDataSourceTableResponseBody {
	s.Success = &v
	return s
}

func (s *CreateDataSourceTableResponseBody) Validate() error {
	return dara.Validate(s)
}
