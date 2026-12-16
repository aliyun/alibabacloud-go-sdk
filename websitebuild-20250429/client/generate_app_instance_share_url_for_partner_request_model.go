// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateAppInstanceShareUrlForPartnerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *GenerateAppInstanceShareUrlForPartnerRequest
	GetBizId() *string
	SetPublishOrderId(v int64) *GenerateAppInstanceShareUrlForPartnerRequest
	GetPublishOrderId() *int64
}

type GenerateAppInstanceShareUrlForPartnerRequest struct {
	// Required. The business ID of the customer website instance, which starts with WS. Pass this parameter as an RPC query parameter. Use the same website ID for subsequent queries as the one used in the initial request.
	//
	// This parameter is required.
	//
	// example:
	//
	// WS20261216000000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// Optional. Omit this parameter for the initial build. For subsequent queries, pass the Module.PublishOrderId returned in the initial response. This is the PC preview publish order ID for the same website and is a 64-bit integer.
	//
	// example:
	//
	// 801234567890123456
	PublishOrderId *int64 `json:"PublishOrderId,omitempty" xml:"PublishOrderId,omitempty"`
}

func (s GenerateAppInstanceShareUrlForPartnerRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateAppInstanceShareUrlForPartnerRequest) GoString() string {
	return s.String()
}

func (s *GenerateAppInstanceShareUrlForPartnerRequest) GetBizId() *string {
	return s.BizId
}

func (s *GenerateAppInstanceShareUrlForPartnerRequest) GetPublishOrderId() *int64 {
	return s.PublishOrderId
}

func (s *GenerateAppInstanceShareUrlForPartnerRequest) SetBizId(v string) *GenerateAppInstanceShareUrlForPartnerRequest {
	s.BizId = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerRequest) SetPublishOrderId(v int64) *GenerateAppInstanceShareUrlForPartnerRequest {
	s.PublishOrderId = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerRequest) Validate() error {
	return dara.Validate(s)
}
