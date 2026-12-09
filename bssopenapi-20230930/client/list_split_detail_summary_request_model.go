// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSplitDetailSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommonFilters(v []*ListSplitDetailSummaryRequestCommonFilters) *ListSplitDetailSummaryRequest
	GetCommonFilters() []*ListSplitDetailSummaryRequestCommonFilters
	SetCostCategoriesFilters(v []*ListSplitDetailSummaryRequestCostCategoriesFilters) *ListSplitDetailSummaryRequest
	GetCostCategoriesFilters() []*ListSplitDetailSummaryRequestCostCategoriesFilters
	SetEcIdAccountIds(v []*ListSplitDetailSummaryRequestEcIdAccountIds) *ListSplitDetailSummaryRequest
	GetEcIdAccountIds() []*ListSplitDetailSummaryRequestEcIdAccountIds
	SetMaxResults(v int32) *ListSplitDetailSummaryRequest
	GetMaxResults() *int32
	SetNbid(v string) *ListSplitDetailSummaryRequest
	GetNbid() *string
	SetNextToken(v string) *ListSplitDetailSummaryRequest
	GetNextToken() *string
	SetPeriod(v *ListSplitDetailSummaryRequestPeriod) *ListSplitDetailSummaryRequest
	GetPeriod() *ListSplitDetailSummaryRequestPeriod
	SetTagFilters(v []*ListSplitDetailSummaryRequestTagFilters) *ListSplitDetailSummaryRequest
	GetTagFilters() []*ListSplitDetailSummaryRequestTagFilters
}

type ListSplitDetailSummaryRequest struct {
	CommonFilters         []*ListSplitDetailSummaryRequestCommonFilters         `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty" type:"Repeated"`
	CostCategoriesFilters []*ListSplitDetailSummaryRequestCostCategoriesFilters `json:"CostCategoriesFilters,omitempty" xml:"CostCategoriesFilters,omitempty" type:"Repeated"`
	EcIdAccountIds        []*ListSplitDetailSummaryRequestEcIdAccountIds        `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty" type:"Repeated"`
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// example:
	//
	// 26842
	Nbid *string `json:"Nbid,omitempty" xml:"Nbid,omitempty"`
	// example:
	//
	// example-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// This parameter is required.
	Period     *ListSplitDetailSummaryRequestPeriod       `json:"Period,omitempty" xml:"Period,omitempty" type:"Struct"`
	TagFilters []*ListSplitDetailSummaryRequestTagFilters `json:"TagFilters,omitempty" xml:"TagFilters,omitempty" type:"Repeated"`
}

func (s ListSplitDetailSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryRequest) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryRequest) GetCommonFilters() []*ListSplitDetailSummaryRequestCommonFilters {
	return s.CommonFilters
}

func (s *ListSplitDetailSummaryRequest) GetCostCategoriesFilters() []*ListSplitDetailSummaryRequestCostCategoriesFilters {
	return s.CostCategoriesFilters
}

func (s *ListSplitDetailSummaryRequest) GetEcIdAccountIds() []*ListSplitDetailSummaryRequestEcIdAccountIds {
	return s.EcIdAccountIds
}

func (s *ListSplitDetailSummaryRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSplitDetailSummaryRequest) GetNbid() *string {
	return s.Nbid
}

func (s *ListSplitDetailSummaryRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSplitDetailSummaryRequest) GetPeriod() *ListSplitDetailSummaryRequestPeriod {
	return s.Period
}

func (s *ListSplitDetailSummaryRequest) GetTagFilters() []*ListSplitDetailSummaryRequestTagFilters {
	return s.TagFilters
}

func (s *ListSplitDetailSummaryRequest) SetCommonFilters(v []*ListSplitDetailSummaryRequestCommonFilters) *ListSplitDetailSummaryRequest {
	s.CommonFilters = v
	return s
}

func (s *ListSplitDetailSummaryRequest) SetCostCategoriesFilters(v []*ListSplitDetailSummaryRequestCostCategoriesFilters) *ListSplitDetailSummaryRequest {
	s.CostCategoriesFilters = v
	return s
}

func (s *ListSplitDetailSummaryRequest) SetEcIdAccountIds(v []*ListSplitDetailSummaryRequestEcIdAccountIds) *ListSplitDetailSummaryRequest {
	s.EcIdAccountIds = v
	return s
}

func (s *ListSplitDetailSummaryRequest) SetMaxResults(v int32) *ListSplitDetailSummaryRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSplitDetailSummaryRequest) SetNbid(v string) *ListSplitDetailSummaryRequest {
	s.Nbid = &v
	return s
}

func (s *ListSplitDetailSummaryRequest) SetNextToken(v string) *ListSplitDetailSummaryRequest {
	s.NextToken = &v
	return s
}

func (s *ListSplitDetailSummaryRequest) SetPeriod(v *ListSplitDetailSummaryRequestPeriod) *ListSplitDetailSummaryRequest {
	s.Period = v
	return s
}

func (s *ListSplitDetailSummaryRequest) SetTagFilters(v []*ListSplitDetailSummaryRequestTagFilters) *ListSplitDetailSummaryRequest {
	s.TagFilters = v
	return s
}

func (s *ListSplitDetailSummaryRequest) Validate() error {
	if s.CommonFilters != nil {
		for _, item := range s.CommonFilters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.CostCategoriesFilters != nil {
		for _, item := range s.CostCategoriesFilters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EcIdAccountIds != nil {
		for _, item := range s.EcIdAccountIds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Period != nil {
		if err := s.Period.Validate(); err != nil {
			return err
		}
	}
	if s.TagFilters != nil {
		for _, item := range s.TagFilters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSplitDetailSummaryRequestCommonFilters struct {
	// example:
	//
	// ProductCode
	FilterField *string `json:"FilterField,omitempty" xml:"FilterField,omitempty"`
	// example:
	//
	// IN
	Operation *string   `json:"Operation,omitempty" xml:"Operation,omitempty"`
	Values    []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListSplitDetailSummaryRequestCommonFilters) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryRequestCommonFilters) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryRequestCommonFilters) GetFilterField() *string {
	return s.FilterField
}

func (s *ListSplitDetailSummaryRequestCommonFilters) GetOperation() *string {
	return s.Operation
}

func (s *ListSplitDetailSummaryRequestCommonFilters) GetValues() []*string {
	return s.Values
}

func (s *ListSplitDetailSummaryRequestCommonFilters) SetFilterField(v string) *ListSplitDetailSummaryRequestCommonFilters {
	s.FilterField = &v
	return s
}

func (s *ListSplitDetailSummaryRequestCommonFilters) SetOperation(v string) *ListSplitDetailSummaryRequestCommonFilters {
	s.Operation = &v
	return s
}

func (s *ListSplitDetailSummaryRequestCommonFilters) SetValues(v []*string) *ListSplitDetailSummaryRequestCommonFilters {
	s.Values = v
	return s
}

func (s *ListSplitDetailSummaryRequestCommonFilters) Validate() error {
	return dara.Validate(s)
}

type ListSplitDetailSummaryRequestCostCategoriesFilters struct {
	// This parameter is required.
	//
	// example:
	//
	// 业务线
	CostCategoriesKey    *string   `json:"CostCategoriesKey,omitempty" xml:"CostCategoriesKey,omitempty"`
	CostCategoriesValues []*string `json:"CostCategoriesValues,omitempty" xml:"CostCategoriesValues,omitempty" type:"Repeated"`
}

func (s ListSplitDetailSummaryRequestCostCategoriesFilters) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryRequestCostCategoriesFilters) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryRequestCostCategoriesFilters) GetCostCategoriesKey() *string {
	return s.CostCategoriesKey
}

func (s *ListSplitDetailSummaryRequestCostCategoriesFilters) GetCostCategoriesValues() []*string {
	return s.CostCategoriesValues
}

func (s *ListSplitDetailSummaryRequestCostCategoriesFilters) SetCostCategoriesKey(v string) *ListSplitDetailSummaryRequestCostCategoriesFilters {
	s.CostCategoriesKey = &v
	return s
}

func (s *ListSplitDetailSummaryRequestCostCategoriesFilters) SetCostCategoriesValues(v []*string) *ListSplitDetailSummaryRequestCostCategoriesFilters {
	s.CostCategoriesValues = v
	return s
}

func (s *ListSplitDetailSummaryRequestCostCategoriesFilters) Validate() error {
	return dara.Validate(s)
}

type ListSplitDetailSummaryRequestEcIdAccountIds struct {
	AccountIds []*int64 `json:"AccountIds,omitempty" xml:"AccountIds,omitempty" type:"Repeated"`
	// example:
	//
	// 100001
	EcId *string `json:"EcId,omitempty" xml:"EcId,omitempty"`
}

func (s ListSplitDetailSummaryRequestEcIdAccountIds) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryRequestEcIdAccountIds) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryRequestEcIdAccountIds) GetAccountIds() []*int64 {
	return s.AccountIds
}

func (s *ListSplitDetailSummaryRequestEcIdAccountIds) GetEcId() *string {
	return s.EcId
}

func (s *ListSplitDetailSummaryRequestEcIdAccountIds) SetAccountIds(v []*int64) *ListSplitDetailSummaryRequestEcIdAccountIds {
	s.AccountIds = v
	return s
}

func (s *ListSplitDetailSummaryRequestEcIdAccountIds) SetEcId(v string) *ListSplitDetailSummaryRequestEcIdAccountIds {
	s.EcId = &v
	return s
}

func (s *ListSplitDetailSummaryRequestEcIdAccountIds) Validate() error {
	return dara.Validate(s)
}

type ListSplitDetailSummaryRequestPeriod struct {
	// example:
	//
	// 2025-08-06
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// example:
	//
	// DAILY
	Granularity *string `json:"Granularity,omitempty" xml:"Granularity,omitempty"`
	// example:
	//
	// 2025-08-06
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListSplitDetailSummaryRequestPeriod) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryRequestPeriod) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryRequestPeriod) GetEndTime() *string {
	return s.EndTime
}

func (s *ListSplitDetailSummaryRequestPeriod) GetGranularity() *string {
	return s.Granularity
}

func (s *ListSplitDetailSummaryRequestPeriod) GetStartTime() *string {
	return s.StartTime
}

func (s *ListSplitDetailSummaryRequestPeriod) SetEndTime(v string) *ListSplitDetailSummaryRequestPeriod {
	s.EndTime = &v
	return s
}

func (s *ListSplitDetailSummaryRequestPeriod) SetGranularity(v string) *ListSplitDetailSummaryRequestPeriod {
	s.Granularity = &v
	return s
}

func (s *ListSplitDetailSummaryRequestPeriod) SetStartTime(v string) *ListSplitDetailSummaryRequestPeriod {
	s.StartTime = &v
	return s
}

func (s *ListSplitDetailSummaryRequestPeriod) Validate() error {
	return dara.Validate(s)
}

type ListSplitDetailSummaryRequestTagFilters struct {
	// This parameter is required.
	//
	// example:
	//
	// department
	TagKey    *string   `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	TagValues []*string `json:"TagValues,omitempty" xml:"TagValues,omitempty" type:"Repeated"`
}

func (s ListSplitDetailSummaryRequestTagFilters) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryRequestTagFilters) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryRequestTagFilters) GetTagKey() *string {
	return s.TagKey
}

func (s *ListSplitDetailSummaryRequestTagFilters) GetTagValues() []*string {
	return s.TagValues
}

func (s *ListSplitDetailSummaryRequestTagFilters) SetTagKey(v string) *ListSplitDetailSummaryRequestTagFilters {
	s.TagKey = &v
	return s
}

func (s *ListSplitDetailSummaryRequestTagFilters) SetTagValues(v []*string) *ListSplitDetailSummaryRequestTagFilters {
	s.TagValues = v
	return s
}

func (s *ListSplitDetailSummaryRequestTagFilters) Validate() error {
	return dara.Validate(s)
}
