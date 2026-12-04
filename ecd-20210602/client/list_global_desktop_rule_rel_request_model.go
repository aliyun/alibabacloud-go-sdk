// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGlobalDesktopRuleRelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizRegionId(v string) *ListGlobalDesktopRuleRelRequest
	GetBizRegionId() *string
	SetBound(v bool) *ListGlobalDesktopRuleRelRequest
	GetBound() *bool
	SetBusinessChannel(v string) *ListGlobalDesktopRuleRelRequest
	GetBusinessChannel() *string
	SetDesktopId(v string) *ListGlobalDesktopRuleRelRequest
	GetDesktopId() *string
	SetDesktopName(v string) *ListGlobalDesktopRuleRelRequest
	GetDesktopName() *string
	SetDesktopStatus(v string) *ListGlobalDesktopRuleRelRequest
	GetDesktopStatus() *string
	SetPageNumber(v int32) *ListGlobalDesktopRuleRelRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListGlobalDesktopRuleRelRequest
	GetPageSize() *int32
	SetRuleId(v string) *ListGlobalDesktopRuleRelRequest
	GetRuleId() *string
	SetRuleType(v string) *ListGlobalDesktopRuleRelRequest
	GetRuleType() *string
}

type ListGlobalDesktopRuleRelRequest struct {
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// Specifies whether the cloud desktop is bound.
	//
	// example:
	//
	// true
	Bound *bool `json:"Bound,omitempty" xml:"Bound,omitempty"`
	// The business channel of WUYING Workspace.
	//
	// example:
	//
	// Enterprise
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The ID of the cloud desktop.
	//
	// example:
	//
	// ecd-asd194dajw1****
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The name of the cloud desktop.
	//
	// example:
	//
	// desktop
	DesktopName *string `json:"DesktopName,omitempty" xml:"DesktopName,omitempty"`
	// The status of the cloud desktop.
	//
	// example:
	//
	// Running
	DesktopStatus *string `json:"DesktopStatus,omitempty" xml:"DesktopStatus,omitempty"`
	// The page number of the current page in a paging query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of entries to return per page in a paging query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The rule ID.
	//
	// example:
	//
	// bwr-de8e12dd9cc64f60966b6cba****
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The rule type.
	//
	// example:
	//
	// ACTION_CONTROL
	RuleType *string `json:"RuleType,omitempty" xml:"RuleType,omitempty"`
}

func (s ListGlobalDesktopRuleRelRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGlobalDesktopRuleRelRequest) GoString() string {
	return s.String()
}

func (s *ListGlobalDesktopRuleRelRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *ListGlobalDesktopRuleRelRequest) GetBound() *bool {
	return s.Bound
}

func (s *ListGlobalDesktopRuleRelRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *ListGlobalDesktopRuleRelRequest) GetDesktopId() *string {
	return s.DesktopId
}

func (s *ListGlobalDesktopRuleRelRequest) GetDesktopName() *string {
	return s.DesktopName
}

func (s *ListGlobalDesktopRuleRelRequest) GetDesktopStatus() *string {
	return s.DesktopStatus
}

func (s *ListGlobalDesktopRuleRelRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGlobalDesktopRuleRelRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGlobalDesktopRuleRelRequest) GetRuleId() *string {
	return s.RuleId
}

func (s *ListGlobalDesktopRuleRelRequest) GetRuleType() *string {
	return s.RuleType
}

func (s *ListGlobalDesktopRuleRelRequest) SetBizRegionId(v string) *ListGlobalDesktopRuleRelRequest {
	s.BizRegionId = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetBound(v bool) *ListGlobalDesktopRuleRelRequest {
	s.Bound = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetBusinessChannel(v string) *ListGlobalDesktopRuleRelRequest {
	s.BusinessChannel = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetDesktopId(v string) *ListGlobalDesktopRuleRelRequest {
	s.DesktopId = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetDesktopName(v string) *ListGlobalDesktopRuleRelRequest {
	s.DesktopName = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetDesktopStatus(v string) *ListGlobalDesktopRuleRelRequest {
	s.DesktopStatus = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetPageNumber(v int32) *ListGlobalDesktopRuleRelRequest {
	s.PageNumber = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetPageSize(v int32) *ListGlobalDesktopRuleRelRequest {
	s.PageSize = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetRuleId(v string) *ListGlobalDesktopRuleRelRequest {
	s.RuleId = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) SetRuleType(v string) *ListGlobalDesktopRuleRelRequest {
	s.RuleType = &v
	return s
}

func (s *ListGlobalDesktopRuleRelRequest) Validate() error {
	return dara.Validate(s)
}
