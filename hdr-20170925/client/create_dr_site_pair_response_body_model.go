// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDrSitePairResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateDrSitePairResponseBody
	GetCode() *string
	SetMessage(v string) *CreateDrSitePairResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateDrSitePairResponseBody
	GetRequestId() *string
	SetSitePairId(v string) *CreateDrSitePairResponseBody
	GetSitePairId() *string
	SetSuccess(v bool) *CreateDrSitePairResponseBody
	GetSuccess() *bool
}

type CreateDrSitePairResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string that corresponds to the error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call is successful, or an error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. This ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the site pair.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateDrSitePairResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDrSitePairResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDrSitePairResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateDrSitePairResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateDrSitePairResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDrSitePairResponseBody) GetSitePairId() *string {
	return s.SitePairId
}

func (s *CreateDrSitePairResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateDrSitePairResponseBody) SetCode(v string) *CreateDrSitePairResponseBody {
	s.Code = &v
	return s
}

func (s *CreateDrSitePairResponseBody) SetMessage(v string) *CreateDrSitePairResponseBody {
	s.Message = &v
	return s
}

func (s *CreateDrSitePairResponseBody) SetRequestId(v string) *CreateDrSitePairResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDrSitePairResponseBody) SetSitePairId(v string) *CreateDrSitePairResponseBody {
	s.SitePairId = &v
	return s
}

func (s *CreateDrSitePairResponseBody) SetSuccess(v bool) *CreateDrSitePairResponseBody {
	s.Success = &v
	return s
}

func (s *CreateDrSitePairResponseBody) Validate() error {
	return dara.Validate(s)
}
