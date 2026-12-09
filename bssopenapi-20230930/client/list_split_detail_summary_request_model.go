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
	// The list of common filter conditions. Each item specifies the filter field, matching operation, and values through FilterField, Operation, and Values. For supported combinations, refer to the supplementary description of request parameters below.
	CommonFilters []*ListSplitDetailSummaryRequestCommonFilters `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty" type:"Repeated"`
	// Filters results by cost category. Each condition specifies a cost category name and the category values to match.
	CostCategoriesFilters []*ListSplitDetailSummaryRequestCostCategoriesFilters `json:"CostCategoriesFilters,omitempty" xml:"CostCategoriesFilters,omitempty" type:"Repeated"`
	// The list of enterprises and accounts. If this parameter is empty, the current account is queried.
	EcIdAccountIds []*ListSplitDetailSummaryRequestEcIdAccountIds `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty" type:"Repeated"`
	// The maximum number of split bill summary records returned per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The ID of the primary sales site. If this parameter is empty, the ID of the sales site to which the current user belongs is used by default.
	//
	// example:
	//
	// 26842
	Nbid *string `json:"Nbid,omitempty" xml:"Nbid,omitempty"`
	// The pagination cursor. Omit this parameter for the first query. To query the next page, pass the NextToken returned from the previous page as is, and keep the billing cycle and filter conditions consistent.
	//
	// example:
	//
	// example-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The billing cycle and time granularity for the query. For daily queries, specify a date range within the same billing month. For monthly queries, specify a single billing month.
	//
	// This parameter is required.
	Period *ListSplitDetailSummaryRequestPeriod `json:"Period,omitempty" xml:"Period,omitempty" type:"Struct"`
	// Filters results by custom tags on cloud resources. Each condition specifies a tag key and the values to match.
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
	// The name of the field used for filtering. For example, ProductCode represents the product code, and FinanceUnitId represents the financial unit ID.
	//
	// example:
	//
	// ProductCode
	FilterField *string `json:"FilterField,omitempty" xml:"FilterField,omitempty"`
	// The matching operation. IN matches the given values. NOT excludes the given values. PREFIX matches by literal prefix. If omitted, IN is used. For the operations supported by each field, refer to the description below.
	//
	// example:
	//
	// IN
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// The list of string values to match with the FilterField. For example, to query Elastic Compute Service (ECS) by ProductCode, pass `["ecs"]`.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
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
	// The cost category name used for filtering.
	//
	// This parameter is required.
	//
	// example:
	//
	// Business line
	CostCategoriesKey *string `json:"CostCategoriesKey,omitempty" xml:"CostCategoriesKey,omitempty"`
	// The list of cost category values to match. If this parameter is omitted or an empty array is passed, records are filtered by the CostCategoriesKey, matching all records that have this cost category.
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
	// The list of account IDs to access. If this parameter is empty, all accounts under the current entity ID are selected.
	AccountIds []*int64 `json:"AccountIds,omitempty" xml:"AccountIds,omitempty" type:"Repeated"`
	// The ID of the enterprise entity.
	//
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
	// Required for daily aggregation. Specify the end date in the YYYY-MM-DD format. The end date can be the same as the start date, but it must fall within the same billing month and cannot be earlier than the start date. For monthly aggregation, this parameter is optional. If specified, it must be the same as StartTime.
	//
	// example:
	//
	// 2025-08-06
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The aggregation granularity. DAILY aggregates data by billing date. MONTHLY aggregates data by billing month.
	//
	// example:
	//
	// DAILY
	Granularity *string `json:"Granularity,omitempty" xml:"Granularity,omitempty"`
	// Required. For daily aggregation, specify the start date in the YYYY-MM-DD format. For monthly aggregation, specify the billing month in the YYYY-MM format.
	//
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
	// The resource tag key used for filtering.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	TagKey *string `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	// The list of tag values to match. If this parameter is omitted or an empty array is passed, resources are filtered by the TagKey, matching all resources that have this tag key.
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
