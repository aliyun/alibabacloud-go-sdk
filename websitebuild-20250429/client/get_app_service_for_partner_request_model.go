// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppServiceForPartnerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *GetAppServiceForPartnerRequest
	GetBizId() *string
	SetInstanceId(v string) *GetAppServiceForPartnerRequest
	GetInstanceId() *string
}

type GetAppServiceForPartnerRequest struct {
	// Required. The ID of the original Wanxiaozhi design service order. The ID starts with WD. Pass this parameter as an RPC query parameter to query the design service order.
	//
	// This parameter is required.
	//
	// example:
	//
	// WD20261218000000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// Optional. The ID of the website instance. The ID starts with WS. Pass this parameter as an RPC query parameter. If provided, the instance must match the website attached to the design service order.
	//
	// example:
	//
	// WS20261218000000000001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s GetAppServiceForPartnerRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAppServiceForPartnerRequest) GoString() string {
	return s.String()
}

func (s *GetAppServiceForPartnerRequest) GetBizId() *string {
	return s.BizId
}

func (s *GetAppServiceForPartnerRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetAppServiceForPartnerRequest) SetBizId(v string) *GetAppServiceForPartnerRequest {
	s.BizId = &v
	return s
}

func (s *GetAppServiceForPartnerRequest) SetInstanceId(v string) *GetAppServiceForPartnerRequest {
	s.InstanceId = &v
	return s
}

func (s *GetAppServiceForPartnerRequest) Validate() error {
	return dara.Validate(s)
}
