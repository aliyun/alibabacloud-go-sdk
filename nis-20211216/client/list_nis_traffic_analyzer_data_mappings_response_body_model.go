// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNisTrafficAnalyzerDataMappingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMappings(v []*ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) *ListNisTrafficAnalyzerDataMappingsResponseBody
	GetMappings() []*ListNisTrafficAnalyzerDataMappingsResponseBodyMappings
	SetMaxResults(v int32) *ListNisTrafficAnalyzerDataMappingsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListNisTrafficAnalyzerDataMappingsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListNisTrafficAnalyzerDataMappingsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListNisTrafficAnalyzerDataMappingsResponseBody
	GetTotalCount() *int32
}

type ListNisTrafficAnalyzerDataMappingsResponseBody struct {
	Mappings []*ListNisTrafficAnalyzerDataMappingsResponseBodyMappings `json:"Mappings,omitempty" xml:"Mappings,omitempty" type:"Repeated"`
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// example:
	//
	// 2A07PfBPlzmmNi/75Qca****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// example:
	//
	// 11111111-2222-3333-4444-555555555555
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// 0
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListNisTrafficAnalyzerDataMappingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListNisTrafficAnalyzerDataMappingsResponseBody) GoString() string {
	return s.String()
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) GetMappings() []*ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	return s.Mappings
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) SetMappings(v []*ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) *ListNisTrafficAnalyzerDataMappingsResponseBody {
	s.Mappings = v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) SetMaxResults(v int32) *ListNisTrafficAnalyzerDataMappingsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) SetNextToken(v string) *ListNisTrafficAnalyzerDataMappingsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) SetRequestId(v string) *ListNisTrafficAnalyzerDataMappingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) SetTotalCount(v int32) *ListNisTrafficAnalyzerDataMappingsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBody) Validate() error {
	if s.Mappings != nil {
		for _, item := range s.Mappings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListNisTrafficAnalyzerDataMappingsResponseBodyMappings struct {
	// example:
	//
	// 2026-11-02 15:56:53
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// example:
	//
	// fl-bp1example****
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// example:
	//
	// 190681413861****
	DataSourceOwnerId *string `json:"DataSourceOwnerId,omitempty" xml:"DataSourceOwnerId,omitempty"`
	// example:
	//
	// cn-hangzhou
	DataSourceRegionId *string `json:"DataSourceRegionId,omitempty" xml:"DataSourceRegionId,omitempty"`
	// example:
	//
	// VpcFlowlog
	DataSourceType *string `json:"DataSourceType,omitempty" xml:"DataSourceType,omitempty"`
	// example:
	//
	// dm-1234567890abcdef****
	MappingId *string `json:"MappingId,omitempty" xml:"MappingId,omitempty"`
	// example:
	//
	// vpc-flowlog-main
	MappingName *string `json:"MappingName,omitempty" xml:"MappingName,omitempty"`
	// example:
	//
	// Added
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// nta-e821ed6cdb504a4e****
	TrafficAnalyzerId *string `json:"TrafficAnalyzerId,omitempty" xml:"TrafficAnalyzerId,omitempty"`
}

func (s ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) String() string {
	return dara.Prettify(s)
}

func (s ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GoString() string {
	return s.String()
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetCreationTime() *string {
	return s.CreationTime
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetDataSourceOwnerId() *string {
	return s.DataSourceOwnerId
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetDataSourceRegionId() *string {
	return s.DataSourceRegionId
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetDataSourceType() *string {
	return s.DataSourceType
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetMappingId() *string {
	return s.MappingId
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetMappingName() *string {
	return s.MappingName
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetStatus() *string {
	return s.Status
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) GetTrafficAnalyzerId() *string {
	return s.TrafficAnalyzerId
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetCreationTime(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.CreationTime = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetDataSourceId(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.DataSourceId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetDataSourceOwnerId(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.DataSourceOwnerId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetDataSourceRegionId(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.DataSourceRegionId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetDataSourceType(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.DataSourceType = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetMappingId(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.MappingId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetMappingName(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.MappingName = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetStatus(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.Status = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) SetTrafficAnalyzerId(v string) *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings {
	s.TrafficAnalyzerId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponseBodyMappings) Validate() error {
	return dara.Validate(s)
}
