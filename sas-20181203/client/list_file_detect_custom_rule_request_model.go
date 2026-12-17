// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFileDetectCustomRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListFileDetectCustomRuleRequest
	GetCurrentPage() *int32
	SetEventName(v string) *ListFileDetectCustomRuleRequest
	GetEventName() *string
	SetIdList(v []*int64) *ListFileDetectCustomRuleRequest
	GetIdList() []*int64
	SetPageSize(v int32) *ListFileDetectCustomRuleRequest
	GetPageSize() *int32
	SetRiskLevel(v string) *ListFileDetectCustomRuleRequest
	GetRiskLevel() *string
	SetSource(v string) *ListFileDetectCustomRuleRequest
	GetSource() *string
	SetStatus(v int32) *ListFileDetectCustomRuleRequest
	GetStatus() *int32
}

type ListFileDetectCustomRuleRequest struct {
	// The current page number. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The name of the threat tag.
	//
	// example:
	//
	// WebShell
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// The rule IDs.
	//
	// example:
	//
	// [8199]
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
	// The number of entries per page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The risk level. Valid values:
	//
	// - **high**: High-risk.
	//
	// - **medium**: Medium-risk.
	//
	// - **low**: Low-risk.
	//
	// example:
	//
	// high
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The product type for which the rule takes effect. Valid values:
	//
	// - **OSS**: Object Storage Service (OSS) file detection.
	//
	// - **NAS**: File Storage NAS file detection.
	//
	// If this parameter is not specified, rules are not filtered by product.
	//
	// example:
	//
	// OSS
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The enabling status. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListFileDetectCustomRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomRuleRequest) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomRuleRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListFileDetectCustomRuleRequest) GetEventName() *string {
	return s.EventName
}

func (s *ListFileDetectCustomRuleRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *ListFileDetectCustomRuleRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFileDetectCustomRuleRequest) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *ListFileDetectCustomRuleRequest) GetSource() *string {
	return s.Source
}

func (s *ListFileDetectCustomRuleRequest) GetStatus() *int32 {
	return s.Status
}

func (s *ListFileDetectCustomRuleRequest) SetCurrentPage(v int32) *ListFileDetectCustomRuleRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListFileDetectCustomRuleRequest) SetEventName(v string) *ListFileDetectCustomRuleRequest {
	s.EventName = &v
	return s
}

func (s *ListFileDetectCustomRuleRequest) SetIdList(v []*int64) *ListFileDetectCustomRuleRequest {
	s.IdList = v
	return s
}

func (s *ListFileDetectCustomRuleRequest) SetPageSize(v int32) *ListFileDetectCustomRuleRequest {
	s.PageSize = &v
	return s
}

func (s *ListFileDetectCustomRuleRequest) SetRiskLevel(v string) *ListFileDetectCustomRuleRequest {
	s.RiskLevel = &v
	return s
}

func (s *ListFileDetectCustomRuleRequest) SetSource(v string) *ListFileDetectCustomRuleRequest {
	s.Source = &v
	return s
}

func (s *ListFileDetectCustomRuleRequest) SetStatus(v int32) *ListFileDetectCustomRuleRequest {
	s.Status = &v
	return s
}

func (s *ListFileDetectCustomRuleRequest) Validate() error {
	return dara.Validate(s)
}
