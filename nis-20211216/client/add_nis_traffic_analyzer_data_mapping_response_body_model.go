// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddNisTrafficAnalyzerDataMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMappingId(v string) *AddNisTrafficAnalyzerDataMappingResponseBody
	GetMappingId() *string
	SetMappingName(v string) *AddNisTrafficAnalyzerDataMappingResponseBody
	GetMappingName() *string
	SetRequestId(v string) *AddNisTrafficAnalyzerDataMappingResponseBody
	GetRequestId() *string
	SetTrafficAnalyzerId(v string) *AddNisTrafficAnalyzerDataMappingResponseBody
	GetTrafficAnalyzerId() *string
}

type AddNisTrafficAnalyzerDataMappingResponseBody struct {
	// 新建的数据源映射 ID。后续修改或移除映射时使用。
	//
	// example:
	//
	// dm-1234567890abcdef****
	MappingId *string `json:"MappingId,omitempty" xml:"MappingId,omitempty"`
	// 数据源映射的名称。
	//
	// example:
	//
	// vpc-flowlog-main
	MappingName *string `json:"MappingName,omitempty" xml:"MappingName,omitempty"`
	// 本次请求的 ID，用于定位调用问题。
	//
	// example:
	//
	// 11111111-2222-3333-4444-555555555555
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 该映射关联的流量分析器 ID。
	//
	// example:
	//
	// nta-e821ed6cdb504a4e****
	TrafficAnalyzerId *string `json:"TrafficAnalyzerId,omitempty" xml:"TrafficAnalyzerId,omitempty"`
}

func (s AddNisTrafficAnalyzerDataMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddNisTrafficAnalyzerDataMappingResponseBody) GoString() string {
	return s.String()
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) GetMappingId() *string {
	return s.MappingId
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) GetMappingName() *string {
	return s.MappingName
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) GetTrafficAnalyzerId() *string {
	return s.TrafficAnalyzerId
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) SetMappingId(v string) *AddNisTrafficAnalyzerDataMappingResponseBody {
	s.MappingId = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) SetMappingName(v string) *AddNisTrafficAnalyzerDataMappingResponseBody {
	s.MappingName = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) SetRequestId(v string) *AddNisTrafficAnalyzerDataMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) SetTrafficAnalyzerId(v string) *AddNisTrafficAnalyzerDataMappingResponseBody {
	s.TrafficAnalyzerId = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
