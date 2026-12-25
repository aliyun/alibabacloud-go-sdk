// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyStorageBundleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ModifyStorageBundleResponseBody
	GetCode() *string
	SetMessage(v string) *ModifyStorageBundleResponseBody
	GetMessage() *string
	SetRequestId(v string) *ModifyStorageBundleResponseBody
	GetRequestId() *string
	SetStorageBundleId(v string) *ModifyStorageBundleResponseBody
	GetStorageBundleId() *string
	SetSuccess(v bool) *ModifyStorageBundleResponseBody
	GetSuccess() *bool
}

type ModifyStorageBundleResponseBody struct {
	// The status code. A value of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The message returned for the request.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 70EACC9C-D07A-4A34-ADA4-77506C42777
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the gateway cluster.
	//
	// example:
	//
	// sb-000ibk4xrlr03qr***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifyStorageBundleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyStorageBundleResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyStorageBundleResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifyStorageBundleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ModifyStorageBundleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyStorageBundleResponseBody) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *ModifyStorageBundleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyStorageBundleResponseBody) SetCode(v string) *ModifyStorageBundleResponseBody {
	s.Code = &v
	return s
}

func (s *ModifyStorageBundleResponseBody) SetMessage(v string) *ModifyStorageBundleResponseBody {
	s.Message = &v
	return s
}

func (s *ModifyStorageBundleResponseBody) SetRequestId(v string) *ModifyStorageBundleResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyStorageBundleResponseBody) SetStorageBundleId(v string) *ModifyStorageBundleResponseBody {
	s.StorageBundleId = &v
	return s
}

func (s *ModifyStorageBundleResponseBody) SetSuccess(v bool) *ModifyStorageBundleResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyStorageBundleResponseBody) Validate() error {
	return dara.Validate(s)
}
