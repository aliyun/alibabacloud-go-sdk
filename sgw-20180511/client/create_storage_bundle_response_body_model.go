// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateStorageBundleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateStorageBundleResponseBody
	GetCode() *string
	SetMessage(v string) *CreateStorageBundleResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateStorageBundleResponseBody
	GetRequestId() *string
	SetStorageBundleId(v string) *CreateStorageBundleResponseBody
	GetStorageBundleId() *string
	SetSuccess(v bool) *CreateStorageBundleResponseBody
	GetSuccess() *bool
}

type CreateStorageBundleResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 2AD80BDC-E05C-4A77-BBAD-5EDAEDE6D333
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the gateway cluster.
	//
	// example:
	//
	// sb-000ibk4xrlr03qrjr***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateStorageBundleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateStorageBundleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateStorageBundleResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateStorageBundleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateStorageBundleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateStorageBundleResponseBody) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *CreateStorageBundleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateStorageBundleResponseBody) SetCode(v string) *CreateStorageBundleResponseBody {
	s.Code = &v
	return s
}

func (s *CreateStorageBundleResponseBody) SetMessage(v string) *CreateStorageBundleResponseBody {
	s.Message = &v
	return s
}

func (s *CreateStorageBundleResponseBody) SetRequestId(v string) *CreateStorageBundleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateStorageBundleResponseBody) SetStorageBundleId(v string) *CreateStorageBundleResponseBody {
	s.StorageBundleId = &v
	return s
}

func (s *CreateStorageBundleResponseBody) SetSuccess(v bool) *CreateStorageBundleResponseBody {
	s.Success = &v
	return s
}

func (s *CreateStorageBundleResponseBody) Validate() error {
	return dara.Validate(s)
}
