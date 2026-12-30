// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryPayAsYouGoQuotaRuleShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccSubObjType(v string) *QueryPayAsYouGoQuotaRuleShrinkRequest
	GetAccSubObjType() *string
	SetAccSubObjValuesShrink(v string) *QueryPayAsYouGoQuotaRuleShrinkRequest
	GetAccSubObjValuesShrink() *string
	SetBillTime(v string) *QueryPayAsYouGoQuotaRuleShrinkRequest
	GetBillTime() *string
}

type QueryPayAsYouGoQuotaRuleShrinkRequest struct {
	// The budget object type. Valid values:
	//
	// - uid
	//
	// - workSpaceId
	//
	// - apiKeyId
	//
	// This parameter is required.
	//
	// example:
	//
	// workSpaceId
	AccSubObjType *string `json:"accSubObjType,omitempty" xml:"accSubObjType,omitempty"`
	// The list of budget objects.
	//
	// - When accSubObjType is set to uid, specify the UID of the Alibaba Cloud account that initiates the request.
	//
	// - When accSubObjType is set to workSpaceId, specify the workspace ID.
	//
	// - When accSubObjType is set to apiKeyId, specify the API key ID.
	//
	// example:
	//
	// ["ws-123abc"]
	AccSubObjValuesShrink *string `json:"accSubObjValues,omitempty" xml:"accSubObjValues,omitempty"`
	// The billing cycle. Format: yyyy-MM-dd HH:mm:ss.
	//
	// >
	//
	// > - If this parameter is left empty, the current time is used by default to locate the billing cycle for rules and cumulative amounts.
	//
	// example:
	//
	// 2026-12-01 00:00:00
	BillTime *string `json:"billTime,omitempty" xml:"billTime,omitempty"`
}

func (s QueryPayAsYouGoQuotaRuleShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryPayAsYouGoQuotaRuleShrinkRequest) GoString() string {
	return s.String()
}

func (s *QueryPayAsYouGoQuotaRuleShrinkRequest) GetAccSubObjType() *string {
	return s.AccSubObjType
}

func (s *QueryPayAsYouGoQuotaRuleShrinkRequest) GetAccSubObjValuesShrink() *string {
	return s.AccSubObjValuesShrink
}

func (s *QueryPayAsYouGoQuotaRuleShrinkRequest) GetBillTime() *string {
	return s.BillTime
}

func (s *QueryPayAsYouGoQuotaRuleShrinkRequest) SetAccSubObjType(v string) *QueryPayAsYouGoQuotaRuleShrinkRequest {
	s.AccSubObjType = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleShrinkRequest) SetAccSubObjValuesShrink(v string) *QueryPayAsYouGoQuotaRuleShrinkRequest {
	s.AccSubObjValuesShrink = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleShrinkRequest) SetBillTime(v string) *QueryPayAsYouGoQuotaRuleShrinkRequest {
	s.BillTime = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleShrinkRequest) Validate() error {
	return dara.Validate(s)
}
