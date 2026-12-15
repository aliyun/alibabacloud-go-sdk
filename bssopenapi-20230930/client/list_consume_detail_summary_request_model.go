// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConsumeDetailSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommonFilters(v []*ListConsumeDetailSummaryRequestCommonFilters) *ListConsumeDetailSummaryRequest
	GetCommonFilters() []*ListConsumeDetailSummaryRequestCommonFilters
	SetDimensionType(v string) *ListConsumeDetailSummaryRequest
	GetDimensionType() *string
	SetEcIdAccountIds(v []*ListConsumeDetailSummaryRequestEcIdAccountIds) *ListConsumeDetailSummaryRequest
	GetEcIdAccountIds() []*ListConsumeDetailSummaryRequestEcIdAccountIds
	SetMaxResults(v int32) *ListConsumeDetailSummaryRequest
	GetMaxResults() *int32
	SetNbid(v string) *ListConsumeDetailSummaryRequest
	GetNbid() *string
	SetNextToken(v string) *ListConsumeDetailSummaryRequest
	GetNextToken() *string
	SetPeriod(v *ListConsumeDetailSummaryRequestPeriod) *ListConsumeDetailSummaryRequest
	GetPeriod() *ListConsumeDetailSummaryRequestPeriod
}

type ListConsumeDetailSummaryRequest struct {
	// The list of billing filter conditions. Each item specifies a field, a matching method, and candidate values. Multiple fields can be combined for filtering.
	//
	// example:
	//
	// [{"FilterField":"ProductCode","Operation":"IN","Values":["ecs"]}]
	CommonFilters []*ListConsumeDetailSummaryRequestCommonFilters `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty" type:"Repeated"`
	// The aggregation dimension. BILLING_ITEM aggregates by billing item, which is the default value. RESOURCE aggregates by resource. PRODUCT aggregates by product. ACCOUNT aggregates by account.
	//
	// example:
	//
	// BILLING_ITEM
	DimensionType *string `json:"DimensionType,omitempty" xml:"DimensionType,omitempty"`
	// The enterprises and their accounts to query. If omitted or an empty list is passed, the current account is queried.
	//
	// example:
	//
	// [{"EcId":"100001","AccountIds":[1234567890123456]}]
	EcIdAccountIds []*ListConsumeDetailSummaryRequestEcIdAccountIds `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty" type:"Repeated"`
	// The maximum number of summary records to return per page. Specify a positive integer.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The ID of the primary sales site. If omitted, the sales site to which the current user belongs is used.
	//
	// example:
	//
	// 26842
	Nbid *string `json:"Nbid,omitempty" xml:"Nbid,omitempty"`
	// The pagination token. Omit this parameter for the first query. For subsequent queries, pass the NextToken returned in the previous response.
	//
	// example:
	//
	// eyJwYWdlIjoyfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The billing period and time granularity for the query. Specify a date range within the same billing month for daily queries, or a single billing month for monthly queries.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Granularity":"DAILY","StartTime":"2025-08-06","EndTime":"2025-08-06"}
	Period *ListConsumeDetailSummaryRequestPeriod `json:"Period,omitempty" xml:"Period,omitempty" type:"Struct"`
}

func (s ListConsumeDetailSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryRequest) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryRequest) GetCommonFilters() []*ListConsumeDetailSummaryRequestCommonFilters {
	return s.CommonFilters
}

func (s *ListConsumeDetailSummaryRequest) GetDimensionType() *string {
	return s.DimensionType
}

func (s *ListConsumeDetailSummaryRequest) GetEcIdAccountIds() []*ListConsumeDetailSummaryRequestEcIdAccountIds {
	return s.EcIdAccountIds
}

func (s *ListConsumeDetailSummaryRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListConsumeDetailSummaryRequest) GetNbid() *string {
	return s.Nbid
}

func (s *ListConsumeDetailSummaryRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListConsumeDetailSummaryRequest) GetPeriod() *ListConsumeDetailSummaryRequestPeriod {
	return s.Period
}

func (s *ListConsumeDetailSummaryRequest) SetCommonFilters(v []*ListConsumeDetailSummaryRequestCommonFilters) *ListConsumeDetailSummaryRequest {
	s.CommonFilters = v
	return s
}

func (s *ListConsumeDetailSummaryRequest) SetDimensionType(v string) *ListConsumeDetailSummaryRequest {
	s.DimensionType = &v
	return s
}

func (s *ListConsumeDetailSummaryRequest) SetEcIdAccountIds(v []*ListConsumeDetailSummaryRequestEcIdAccountIds) *ListConsumeDetailSummaryRequest {
	s.EcIdAccountIds = v
	return s
}

func (s *ListConsumeDetailSummaryRequest) SetMaxResults(v int32) *ListConsumeDetailSummaryRequest {
	s.MaxResults = &v
	return s
}

func (s *ListConsumeDetailSummaryRequest) SetNbid(v string) *ListConsumeDetailSummaryRequest {
	s.Nbid = &v
	return s
}

func (s *ListConsumeDetailSummaryRequest) SetNextToken(v string) *ListConsumeDetailSummaryRequest {
	s.NextToken = &v
	return s
}

func (s *ListConsumeDetailSummaryRequest) SetPeriod(v *ListConsumeDetailSummaryRequestPeriod) *ListConsumeDetailSummaryRequest {
	s.Period = v
	return s
}

func (s *ListConsumeDetailSummaryRequest) Validate() error {
	if s.CommonFilters != nil {
		for _, item := range s.CommonFilters {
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
	return nil
}

type ListConsumeDetailSummaryRequestCommonFilters struct {
	// The name of the filter field. For example, use ProductCode to filter cloud products and CommodityCode to filter commodities. For available fields and operations, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// ProductCode
	FilterField *string `json:"FilterField,omitempty" xml:"FilterField,omitempty"`
	// The matching method. The operator is case-insensitive. IN indicates including any candidate value, which is the default value. NOT indicates excluding candidate values. PREFIX indicates matching a specified prefix. For the operations supported by each field, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// IN
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// The candidate values for the field. The elements are strings. For example, pass the product code when filtering by cloud product.
	//
	// example:
	//
	// ["ecs"]
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListConsumeDetailSummaryRequestCommonFilters) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryRequestCommonFilters) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryRequestCommonFilters) GetFilterField() *string {
	return s.FilterField
}

func (s *ListConsumeDetailSummaryRequestCommonFilters) GetOperation() *string {
	return s.Operation
}

func (s *ListConsumeDetailSummaryRequestCommonFilters) GetValues() []*string {
	return s.Values
}

func (s *ListConsumeDetailSummaryRequestCommonFilters) SetFilterField(v string) *ListConsumeDetailSummaryRequestCommonFilters {
	s.FilterField = &v
	return s
}

func (s *ListConsumeDetailSummaryRequestCommonFilters) SetOperation(v string) *ListConsumeDetailSummaryRequestCommonFilters {
	s.Operation = &v
	return s
}

func (s *ListConsumeDetailSummaryRequestCommonFilters) SetValues(v []*string) *ListConsumeDetailSummaryRequestCommonFilters {
	s.Values = v
	return s
}

func (s *ListConsumeDetailSummaryRequestCommonFilters) Validate() error {
	return dara.Validate(s)
}

type ListConsumeDetailSummaryRequestEcIdAccountIds struct {
	// The list of account IDs to query under the enterprise. If left empty, all accounts that you have permission to query under the enterprise are selected.
	//
	// example:
	//
	// [1234567890123456]
	AccountIds []*int64 `json:"AccountIds,omitempty" xml:"AccountIds,omitempty" type:"Repeated"`
	// The ID of the enterprise entity to query. Use this parameter together with AccountIds in the same item.
	//
	// example:
	//
	// 100001
	EcId *string `json:"EcId,omitempty" xml:"EcId,omitempty"`
}

func (s ListConsumeDetailSummaryRequestEcIdAccountIds) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryRequestEcIdAccountIds) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryRequestEcIdAccountIds) GetAccountIds() []*int64 {
	return s.AccountIds
}

func (s *ListConsumeDetailSummaryRequestEcIdAccountIds) GetEcId() *string {
	return s.EcId
}

func (s *ListConsumeDetailSummaryRequestEcIdAccountIds) SetAccountIds(v []*int64) *ListConsumeDetailSummaryRequestEcIdAccountIds {
	s.AccountIds = v
	return s
}

func (s *ListConsumeDetailSummaryRequestEcIdAccountIds) SetEcId(v string) *ListConsumeDetailSummaryRequestEcIdAccountIds {
	s.EcId = &v
	return s
}

func (s *ListConsumeDetailSummaryRequestEcIdAccountIds) Validate() error {
	return dara.Validate(s)
}

type ListConsumeDetailSummaryRequestPeriod struct {
	// Required for daily aggregation. Specify the end date in YYYY-MM-DD format. The end date can be the same as the start date, must be within the same billing month, and must not be earlier than the start date. Optional for monthly aggregation. If specified, it must be the same as StartTime.
	//
	// example:
	//
	// 2025-08-06
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Required. DAILY indicates daily aggregation, and MONTHLY indicates monthly aggregation.
	//
	// example:
	//
	// DAILY
	Granularity *string `json:"Granularity,omitempty" xml:"Granularity,omitempty"`
	// Required. Specify the start date in YYYY-MM-DD format for daily aggregation, or the billing month in YYYY-MM format for monthly aggregation.
	//
	// example:
	//
	// 2025-08-06
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListConsumeDetailSummaryRequestPeriod) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryRequestPeriod) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryRequestPeriod) GetEndTime() *string {
	return s.EndTime
}

func (s *ListConsumeDetailSummaryRequestPeriod) GetGranularity() *string {
	return s.Granularity
}

func (s *ListConsumeDetailSummaryRequestPeriod) GetStartTime() *string {
	return s.StartTime
}

func (s *ListConsumeDetailSummaryRequestPeriod) SetEndTime(v string) *ListConsumeDetailSummaryRequestPeriod {
	s.EndTime = &v
	return s
}

func (s *ListConsumeDetailSummaryRequestPeriod) SetGranularity(v string) *ListConsumeDetailSummaryRequestPeriod {
	s.Granularity = &v
	return s
}

func (s *ListConsumeDetailSummaryRequestPeriod) SetStartTime(v string) *ListConsumeDetailSummaryRequestPeriod {
	s.StartTime = &v
	return s
}

func (s *ListConsumeDetailSummaryRequestPeriod) Validate() error {
	return dara.Validate(s)
}
