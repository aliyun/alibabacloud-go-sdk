// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryPayAsYouGoQuotaRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccSubObjType(v string) *QueryPayAsYouGoQuotaRuleRequest
	GetAccSubObjType() *string
	SetAccSubObjValues(v []*string) *QueryPayAsYouGoQuotaRuleRequest
	GetAccSubObjValues() []*string
	SetBillTime(v string) *QueryPayAsYouGoQuotaRuleRequest
	GetBillTime() *string
}

type QueryPayAsYouGoQuotaRuleRequest struct {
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
	AccSubObjValues []*string `json:"accSubObjValues,omitempty" xml:"accSubObjValues,omitempty" type:"Repeated"`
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

func (s QueryPayAsYouGoQuotaRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryPayAsYouGoQuotaRuleRequest) GoString() string {
	return s.String()
}

func (s *QueryPayAsYouGoQuotaRuleRequest) GetAccSubObjType() *string {
	return s.AccSubObjType
}

func (s *QueryPayAsYouGoQuotaRuleRequest) GetAccSubObjValues() []*string {
	return s.AccSubObjValues
}

func (s *QueryPayAsYouGoQuotaRuleRequest) GetBillTime() *string {
	return s.BillTime
}

func (s *QueryPayAsYouGoQuotaRuleRequest) SetAccSubObjType(v string) *QueryPayAsYouGoQuotaRuleRequest {
	s.AccSubObjType = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleRequest) SetAccSubObjValues(v []*string) *QueryPayAsYouGoQuotaRuleRequest {
	s.AccSubObjValues = v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleRequest) SetBillTime(v string) *QueryPayAsYouGoQuotaRuleRequest {
	s.BillTime = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleRequest) Validate() error {
	return dara.Validate(s)
}
