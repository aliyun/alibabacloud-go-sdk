// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSitePairResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteSitePairResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteSitePairResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteSitePairResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteSitePairResponseBody
	GetSuccess() *bool
}

type DeleteSitePairResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 26365F46-16D9-5A56-B1EF-62D12C04E071
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteSitePairResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSitePairResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSitePairResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteSitePairResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteSitePairResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSitePairResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteSitePairResponseBody) SetCode(v string) *DeleteSitePairResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteSitePairResponseBody) SetMessage(v string) *DeleteSitePairResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteSitePairResponseBody) SetRequestId(v string) *DeleteSitePairResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSitePairResponseBody) SetSuccess(v bool) *DeleteSitePairResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteSitePairResponseBody) Validate() error {
	return dara.Validate(s)
}
