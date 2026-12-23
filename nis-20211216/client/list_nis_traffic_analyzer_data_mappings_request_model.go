// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNisTrafficAnalyzerDataMappingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetDataSourceId() *string
	SetDataSourceRegionId(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetDataSourceRegionId() *string
	SetDataSourceType(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetDataSourceType() *string
	SetMappingId(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetMappingId() *string
	SetMappingName(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetMappingName() *string
	SetMaxResults(v int32) *ListNisTrafficAnalyzerDataMappingsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetNextToken() *string
	SetStatus(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetStatus() *string
	SetTrafficAnalyzerId(v string) *ListNisTrafficAnalyzerDataMappingsRequest
	GetTrafficAnalyzerId() *string
}

type ListNisTrafficAnalyzerDataMappingsRequest struct {
	// example:
	//
	// fl-bp1example****
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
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
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// example:
	//
	// 2A07PfBPlzmmNi/75Qca****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// example:
	//
	// Added
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// nta-e821ed6cdb504a4e****
	TrafficAnalyzerId *string `json:"TrafficAnalyzerId,omitempty" xml:"TrafficAnalyzerId,omitempty"`
}

func (s ListNisTrafficAnalyzerDataMappingsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListNisTrafficAnalyzerDataMappingsRequest) GoString() string {
	return s.String()
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetDataSourceRegionId() *string {
	return s.DataSourceRegionId
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetDataSourceType() *string {
	return s.DataSourceType
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetMappingId() *string {
	return s.MappingId
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetMappingName() *string {
	return s.MappingName
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) GetTrafficAnalyzerId() *string {
	return s.TrafficAnalyzerId
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetDataSourceId(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.DataSourceId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetDataSourceRegionId(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.DataSourceRegionId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetDataSourceType(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.DataSourceType = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetMappingId(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.MappingId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetMappingName(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.MappingName = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetMaxResults(v int32) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetNextToken(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.NextToken = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetStatus(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.Status = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) SetTrafficAnalyzerId(v string) *ListNisTrafficAnalyzerDataMappingsRequest {
	s.TrafficAnalyzerId = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsRequest) Validate() error {
	return dara.Validate(s)
}
