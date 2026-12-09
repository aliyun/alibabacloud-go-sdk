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
	CommonFilters []*ListConsumeDetailSummaryRequestCommonFilters `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty" type:"Repeated"`
	// example:
	//
	// BILLING_ITEM
	DimensionType  *string                                          `json:"DimensionType,omitempty" xml:"DimensionType,omitempty"`
	EcIdAccountIds []*ListConsumeDetailSummaryRequestEcIdAccountIds `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty" type:"Repeated"`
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
	// eyJwYWdlIjoyfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// This parameter is required.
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
	AccountIds []*int64 `json:"AccountIds,omitempty" xml:"AccountIds,omitempty" type:"Repeated"`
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
