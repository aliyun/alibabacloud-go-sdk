// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyNisTrafficAnalyzerDataMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMappingId(v string) *ModifyNisTrafficAnalyzerDataMappingResponseBody
	GetMappingId() *string
	SetRequestId(v string) *ModifyNisTrafficAnalyzerDataMappingResponseBody
	GetRequestId() *string
}

type ModifyNisTrafficAnalyzerDataMappingResponseBody struct {
	// The ID of the data source mapping involved in this operation.
	//
	// example:
	//
	// dm-1234567890abcdef****
	MappingId *string `json:"MappingId,omitempty" xml:"MappingId,omitempty"`
	// The ID of the request. You can use the ID to troubleshoot issues.
	//
	// example:
	//
	// 11111111-2222-3333-4444-555555555555
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyNisTrafficAnalyzerDataMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyNisTrafficAnalyzerDataMappingResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponseBody) GetMappingId() *string {
	return s.MappingId
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponseBody) SetMappingId(v string) *ModifyNisTrafficAnalyzerDataMappingResponseBody {
	s.MappingId = &v
	return s
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponseBody) SetRequestId(v string) *ModifyNisTrafficAnalyzerDataMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
