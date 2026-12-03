// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSitePairResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateSitePairResponseBody
	GetCode() *string
	SetMessage(v string) *CreateSitePairResponseBody
	GetMessage() *string
	SetPrimarySiteId(v string) *CreateSitePairResponseBody
	GetPrimarySiteId() *string
	SetRequestId(v string) *CreateSitePairResponseBody
	GetRequestId() *string
	SetSecondarySiteId(v string) *CreateSitePairResponseBody
	GetSecondarySiteId() *string
	SetSitePairId(v string) *CreateSitePairResponseBody
	GetSitePairId() *string
	SetSuccess(v bool) *CreateSitePairResponseBody
	GetSuccess() *bool
}

type CreateSitePairResponseBody struct {
	// The return code.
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
	// The ID of the primary site.
	//
	// example:
	//
	// si-0001jntih0phb0i2w1ya
	PrimarySiteId *string `json:"PrimarySiteId,omitempty" xml:"PrimarySiteId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D14F1EB0-30B7-5A38-92E7-C2D11077D5CA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the secondary site.
	//
	// example:
	//
	// si-000imvpcegvbh6i5kd2u
	SecondarySiteId *string `json:"SecondarySiteId,omitempty" xml:"SecondarySiteId,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-000bvn4shsuhq4cph5i8
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateSitePairResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSitePairResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSitePairResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateSitePairResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateSitePairResponseBody) GetPrimarySiteId() *string {
	return s.PrimarySiteId
}

func (s *CreateSitePairResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSitePairResponseBody) GetSecondarySiteId() *string {
	return s.SecondarySiteId
}

func (s *CreateSitePairResponseBody) GetSitePairId() *string {
	return s.SitePairId
}

func (s *CreateSitePairResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateSitePairResponseBody) SetCode(v string) *CreateSitePairResponseBody {
	s.Code = &v
	return s
}

func (s *CreateSitePairResponseBody) SetMessage(v string) *CreateSitePairResponseBody {
	s.Message = &v
	return s
}

func (s *CreateSitePairResponseBody) SetPrimarySiteId(v string) *CreateSitePairResponseBody {
	s.PrimarySiteId = &v
	return s
}

func (s *CreateSitePairResponseBody) SetRequestId(v string) *CreateSitePairResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSitePairResponseBody) SetSecondarySiteId(v string) *CreateSitePairResponseBody {
	s.SecondarySiteId = &v
	return s
}

func (s *CreateSitePairResponseBody) SetSitePairId(v string) *CreateSitePairResponseBody {
	s.SitePairId = &v
	return s
}

func (s *CreateSitePairResponseBody) SetSuccess(v bool) *CreateSitePairResponseBody {
	s.Success = &v
	return s
}

func (s *CreateSitePairResponseBody) Validate() error {
	return dara.Validate(s)
}
